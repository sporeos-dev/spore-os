// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package node

import (
	"bufio"
	"errors"
	"io"
	"net"
	"spored/internal/base"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	node_event "spored/internal/event/node"
	"spored/internal/hyphae"
	"spored/internal/manifest"
	"spored/internal/manifestloader"
	"spored/internal/node/broadcast_node"
	"spored/internal/node/guard_node"
	"spored/internal/node/mutate_node"
	"spored/internal/node/request_node"
	"spored/internal/node/response_node"
	"spored/internal/node/role_node"
	"spored/internal/node/witness_node"
	"spored/internal/pal"
	reg_el "spored/internal/registry/element"
	"spored/internal/spore"
	"spored/internal/utilities/error"
	"spored/internal/utilities/out"
	"spored/internal/utilities/status"
	"spored/internal/witness"
	"strings"
	"sync"
	"time"
)

var _ message_event.IBeforeMessageHandler = (*Single)(nil)
var _ node_event.INodeConnectionHandler = (*Single)(nil)

type Single struct {
	*base.Base
	registry *reg_el.Element
	manifest *manifest.Manifest

	mu     sync.RWMutex
	conn   net.Conn
	reader *bufio.Reader
	writer *writer

	// events
	broadcastHandler *broadcast_node.BroadcastHandler
	guardHandler     *guard_node.GuardHandler
	hintHandler      *role_node.HintHandler
	mutateHandler    *mutate_node.MutateHandler
	requestHandler   *request_node.RequestHandler
	responseHandler  *response_node.ResponseHandler
	streamHandler    *role_node.StreamHandler
	witnessHandler   *witness_node.WitnessHandler
}

type State struct {
	Connected bool
	Pid       int
}

//
//
// ctor/dtor
//

func New(registry *reg_el.Element) *Single {

	s := &Single{
		Base:     base.New().Set("node", registry.ID),
		registry: registry,
		manifest: nil,

		broadcastHandler: broadcast_node.New(),
		guardHandler:     guard_node.New(),
		hintHandler:      role_node.Hint(),
		mutateHandler:    mutate_node.New(),
		requestHandler:   request_node.New(),
		responseHandler:  response_node.New(),
		streamHandler:    role_node.New(),
		witnessHandler:   witness_node.New(),
	}

	s.manifest = manifest.New(registry, s)
	if manifestloader.Load(s.manifest) {
		s.manifest.Verify()
	}

	return s
}

func (s *Single) Close() {

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.manifest != nil {
		s.manifest.Close()
	}

	if s.conn != nil {
		s.conn.Close()
	}
}

func (s *Single) Manifest() *manifest.Manifest {
	return s.manifest
}

func (s *Single) GetSpawnInfo() (string, manifest.Namespace, bool) {
	if s.manifest == nil || s.manifest.ID == "" || s.registry == nil || s.registry.Binary == "" {
		return "", "", false
	}
	return s.registry.Binary, s.manifest.Namespace, true
}

// before message event
func (s *Single) OnBeforeMessage() {
	if s.manifest == nil {
		return
	}

	switch s.manifest.Status.Get() {
	case status.Unverified:
		s.manifest.Verify()
	case status.RequiresUserSpace:
		s.manifest.Verify()
	case status.RequiresDeveloper:
		s.manifest.Verify()
	default:
		// already verified
		// or failed verification
		// either way, nothing to do
		return
	}
}

// inotifier
// used in manifest to run events
func (s *Single) Announce(m *manifest.Manifest) {
	man := manifest_event.New(m)
	event.Dispatch().ManifestAnnouncement.Notify(man)
	event.Subscribe(s)

	s.broadcastHandler.Open(s.manifest)
	if len(m.Guards) > 0 {
		s.guardHandler.Open(m.ID)
	}
	s.hintHandler.Open(s.manifest)
	if len(m.Mutates) > 0 {
		s.mutateHandler.Open(m.ID)
	}
	s.requestHandler.Open(s.manifest)
	s.responseHandler.Open(s.manifest)
	s.streamHandler.Open(s.manifest)
	s.witnessHandler.Open(s.manifest)
}

func (s *Single) Withdraw(m *manifest.Manifest) {
	s.broadcastHandler.Close()
	s.guardHandler.Close()
	s.hintHandler.Close()
	s.mutateHandler.Close()
	s.requestHandler.Close()
	s.responseHandler.Close()
	s.streamHandler.Close()
	s.witnessHandler.Close()

	man := manifest_event.New(m)
	event.Dispatch().ManifestWithdrawal.Notify(man)
	event.Unsubscribe(s)
}

func (s *Single) Autostart() {
	if s.manifest == nil {
		return
	}

	if s.manifest.Launch != manifest.Auto {
		return
	}

	if s.IsConnected() {
		return
	}

	if s.manifest.Launch == manifest.Auto {
		if s.manifest.Namespace == manifest.Hyphae {
			ok := hyphae.Hspawn(s.manifest.GetBinaryPath())
			if !ok {
				witness.Error(error.ConnectionFailure, error.Node, "auto-spawn failure")
			}
		} else {
			ok := spore.NodeSpawn(s.manifest.ID)
			if !ok {
				witness.Error(error.ConnectionFailure, error.Node, "auto-spawn failure")
			}
		}
	}
}

func (s *Single) OnNodeConnection(id string) {
	if id == "dev.sporeos.HYPHAE" {
		s.Autostart()
	}
}

//
//
// handles incoming connection
//

func (s *Single) IsConnected() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.conn != nil
}

func (s *Single) HandleConnection(conn net.Conn, reader *bufio.Reader, wr *bufio.Writer) {

	writer := newWriter(conn, wr, s.registry.ID)

	err := s.checkManifestForFailure()
	if err != nil {
		witness.Error(error.HandshakeDenial, error.Node, "manifest failure")
		wr.WriteString("FAIL manifest failure\n")
		wr.Flush()
		conn.Close()
		event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
		return
	}

	s.manifest.Verify()
	if s.manifest.Status.Get() == status.RequiresDeveloper {

		if s.registry.Checksum == string(manifest.Developer) {
			s.manifest.Status.Set(status.Verified)
		} else {
			witness.Error(error.HandshakeDenial, error.Node, "developer checksum mismatch")
			wr.WriteString("FAIL developer checksum mismatch\n")
			wr.Flush()
			conn.Close()
			event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
			return
		}

	} else if s.manifest.Status.Get() == status.RequiresUserSpace {

		checksum, ok := hyphae.FileHash(s.manifest.Path)
		if !ok {
			witness.Error(error.HandshakeDenial, error.Node, "hash error")
			wr.WriteString("FAIL hash error\n")
			wr.Flush()
			conn.Close()
			event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
			return
		}
		if checksum == s.manifest.ExpectedChecksum {
			s.manifest.Status.Set(status.Verified)
		} else {
			s.manifest.Status.Set(status.FailedChecksum)
			witness.Error(error.HandshakeDenial, error.Node, "failed manifest verification")
			wr.WriteString("FAIL manifest verification\n")
			wr.Flush()
			conn.Close()
			event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
			return
		}
	}

	err = s.checkManifestForFailure()
	if err != nil {
		witness.Error(error.HandshakeDenial, error.Node, "manifest failure")
		wr.WriteString("FAIL manifest failure\n")
		wr.Flush()
		conn.Close()
		event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
		return
	}

	if !manifestloader.Load(s.manifest) {
		witness.Error(error.HandshakeDenial, error.Node, "manifest load failed")
		wr.WriteString("FAIL manifest load failed\n")
		wr.Flush()
		conn.Close()
		event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
		return
	}
	err = s.checkManifestForFailure()
	if err != nil {
		witness.Error(error.HandshakeDenial, error.Node, "manifest failure")
		wr.WriteString("FAIL manifest failure\n")
		wr.Flush()
		conn.Close()
		event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
		return
	}

	if s.manifest.Status.Get() != status.Verified {
		witness.Error(error.HandshakeDenial, error.Node, "manifest not verified")
		wr.WriteString("FAIL manifest not verified\n")
		wr.Flush()
		conn.Close()
		event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
		return
	}

	var b *binary
	if s.manifest.Trust == manifest.Developer {
		b = newDeveloperBinary(s.registry)
	} else {
		b = newBinary(s.registry)
	}
	err = s.checkBinaryForFailure(b)
	if err != nil {
		witness.Error(error.HandshakeDenial, error.Node, "binary failure")
		wr.WriteString("FAIL binary failure\n")
		wr.Flush()
		conn.Close()
		event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
		return
	}

	b.verify(conn)
	if b.status.Get() == status.RequiresUserSpace {
		if s.registry.ID == "dev.sporeos.HYPHAE" && !s.IsConnected() {
			witness.Error(error.HandshakeDenial, error.Node, "hyphae cannot verify itself")
			wr.WriteString("FAIL binary verification unavailable\n")
			wr.Flush()
			conn.Close()
			event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
			return
		}

		pid, erro := pal.ProcessID(conn)
		if erro != nil {
			witness.Error(error.HandshakeDenial, error.Node, "failed to get pid")
			wr.WriteString("FAIL failed to get pid\n")
			wr.Flush()
			conn.Close()
			event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
			return
		}

		checksum, ok := hyphae.BinaryHash(pid)
		if !ok {
			witness.Error(error.HandshakeDenial, error.Node, "failed binary hash")
			wr.WriteString("FAIL binary hash\n")
			wr.Flush()
			conn.Close()
			event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
			return
		}
		if checksum == s.registry.BinaryChecksum {
			b.status.Set(status.Verified)
		} else {
			b.status.Set(status.FailedChecksum)
			witness.Error(error.HandshakeDenial, error.Node, "failed manifest verification")
			wr.WriteString("FAIL manifest verification\n")
			wr.Flush()
			conn.Close()
			event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
			return
		}
	}
	err = s.checkBinaryForFailure(b)
	if err != nil {
		witness.Error(error.HandshakeDenial, error.Node, "binary failure")
		wr.WriteString("FAIL binary failure\n")
		wr.Flush()
		conn.Close()
		event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
		return
	}

	if b.status.Get() != status.Verified {
		witness.Error(error.HandshakeDenial, error.Node, "unknown binary verification failure")
		wr.WriteString("FAIL binary verification\n")
		wr.Flush()
		conn.Close()
		event.Dispatch().NodeConnectionFailure.Notify(s.registry.ID)
		return
	}

	writer.WriteRaw("OK")
	s.activateConnection(conn, reader, writer)

	// register parts to the event system
	s.broadcastHandler.Connect(s.writer)
	s.guardHandler.Connect(s.writer)
	s.hintHandler.Connect(s.writer)
	s.mutateHandler.Connect(s.writer)
	s.requestHandler.Connect(s.writer)
	s.responseHandler.Connect(s.writer)
	s.streamHandler.Connect(s.writer)
	s.witnessHandler.Connect(s.writer)

	witness.Spore("handshake successful", out.Pair("node", s.registry.ID))
	event.Dispatch().NodeConnection.Notify(s.registry.ID)
}

func (s *Single) activateConnection(conn net.Conn, reader *bufio.Reader, writer *writer) {
	_ = conn.SetReadDeadline(time.Time{})

	s.mu.Lock()
	s.conn = conn
	s.reader = reader
	s.writer = writer
	s.mu.Unlock()

	go s.listen()
}

// readStatus reports the outcome of readMessage without spelling the builtin
// error interface, which is shadowed in this file by the utilities/error import.
type readStatus int

type readError interface {
	Error() string
}

const (
	readOK readStatus = iota
	readClosed
	readFailure
)

func (s *Single) readMessage() (string, readStatus, readError) {
	for {
		raw, readErr := s.reader.ReadString('\n')
		if readErr != nil {
			if readErr == io.EOF || errors.Is(readErr, net.ErrClosed) {
				return "", readClosed, readErr
			}
			return "", readFailure, readErr
		}

		line := strings.TrimSuffix(strings.TrimSuffix(raw, "\n"), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		return line, readOK, nil
	}
}

func (s *Single) listen() {
	ready := false

listen:
	for {
		raw, status, readErr := s.readMessage()
		switch status {
		case readClosed:
			witness.Spore("node disconnecting", out.Pair("node", s.registry.ID))
			break listen
		case readFailure:
			if pal.IsTerminalPeerReadError(readErr) {
				witness.Spore(
					"node connection ended",
					out.Pair("node", s.registry.ID),
					out.Pair("error", readErr.Error()))
				break listen
			}

			witness.Error(
				error.ConnectionFailure,
				error.Node,
				"read failure",
				out.Pair("node", s.registry.ID),
				out.Pair("error", readErr.Error()))

			if !isRetryableReadError(readErr) {
				break listen
			}
			continue
		}

		if raw == "READY" {
			if !ready {
				ready = true
				event.Dispatch().NodeReady.Notify(s.registry.ID)
			}
			continue
		}

		msg := message_event.Raw(raw, s.registry.ID)
		event.Dispatch().Message.Notify(msg)
	}

	s.broadcastHandler.Disconnect()
	s.guardHandler.Disconnect()
	s.hintHandler.Disconnect()
	s.mutateHandler.Disconnect()
	s.requestHandler.Disconnect()
	s.responseHandler.Disconnect()
	s.streamHandler.Disconnect()
	s.witnessHandler.Disconnect()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.reader = nil
	s.writer = nil
	s.conn.Close()
	s.conn = nil

	event.Dispatch().NodeDisconnection.Notify(s.registry.ID)
}

func isRetryableReadError(readErr readError) bool {
	netErr, ok := readErr.(net.Error)
	return ok && netErr.Timeout()
}

func (s *Single) ProcessID() (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.conn == nil {
		return 0, false
	}
	pid, err := pal.ProcessID(s.conn)
	if err != nil || pid <= 0 {
		return 0, false
	}
	return pid, true
}

//
//
// private
//

func (s *Single) checkManifestForFailure() *error.Error {
	st := s.manifest.Status.Get()
	switch st {
	case status.Missing:
		return error.New(
			error.HandshakeDenial,
			error.Spore,
			"missing manifest",
			out.Pair("node", s.registry.ID))
	case status.FailedChecksum:
		return error.New(
			error.HandshakeDenial,
			error.Spore,
			"invalid manifest",
			out.Pair("node", s.registry.ID),
			out.Pair("expected_checksum", s.manifest.ExpectedChecksum))
	case status.Malformed:
		return error.New(
			error.HandshakeDenial,
			error.Spore,
			"malformed manifest",
			out.Pair("node", s.registry.ID))
	}
	return nil
}

func (s *Single) checkBinaryForFailure(b *binary) *error.Error {
	st := b.status.Get()
	switch st {
	case status.Missing:
		return error.New(
			error.HandshakeDenial,
			error.Spore,
			"missing binary",
			out.Pair("node", s.registry.ID),
			out.Pair("path", b.path))
	case status.FailedChecksum:
		return error.New(
			error.HandshakeDenial,
			error.Spore,
			"failed checksum",
			out.Pair("node", s.registry.ID),
			out.Pair("expected_checksum", b.expectedChecksum))
	case status.Malformed:
		return error.New(
			error.HandshakeDenial,
			error.Spore,
			"malformed (canary)",
			out.Pair("node", s.registry.ID))
	}
	return nil
}
