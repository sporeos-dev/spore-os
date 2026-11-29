package spore

import (
	"fmt"
	"slices"
	"spored/internal/cparser"
	"spored/internal/event"
	sync_event "spored/internal/event/sync"
	"spored/internal/utilities/error"
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"sync/atomic"
)

func IoConfirm(requester, body string, lines []string) (bool, bool) {

	// setup
	cmd := "io.confirm"
	handle := makeHandle()
	var raw string
	if lines == nil {
		raw = fmt.Sprintf("%s ~%s %s", cmd, handle, out.Pair("body", body))
	} else {
		linesstr := "[ "
		for i, l := range lines {
			if i > 0 {
				linesstr += ", "
			}
			linesstr += "'" + l + "'"
		}
		linesstr += " ]"
		raw = fmt.Sprintf("%s ~%s %s lines=%s", cmd, handle, out.Pair("body", body), linesstr)
	}

	// send & receive
	sreq := sync_event.Request(raw, "dev.sporeos.SPORE:" + requester)
	event.Dispatch().SynchronizedRequest.Notify(sreq)
	srep := sreq.Response()
	if srep == nil {
		witness.Error(error.Missing, error.Spore, "missing response")
		return false, false
	}

	pm, ok := cparser.ParseAndValidate(srep.Message())
	if !ok {
		// witnessed in ParseAndValidate
		return false, false
	}

	// error/cancellation
	if slices.Contains(pm.Flags, "error") ||
	   slices.Contains(pm.Flags, "cancel") {
		return false, false
	}

	if slices.Contains(pm.Flags, "no") {
		return false, true
	} else if slices.Contains(pm.Flags, "yes") {
		return true, true
	} else {
		witness.Error(error.Generic, error.Spore, "unexpected response")
		return false, false
	}
}

func NodeSpawn(node string) bool {

	// setup
	cmd := "dev.sporeos.SPORE.node.spawn"
	handle := makeHandle()
	raw := fmt.Sprintf("%s ~%s node=%s", cmd, handle, node)

	// send & receive
	sreq := sync_event.Request(raw, "dev.sporeos.SPORE")
	event.Dispatch().SynchronizedRequest.Notify(sreq)
	srep := sreq.Response()
	if srep == nil {
		witness.Error(error.Missing, error.Spore, "missing response")
		return false
	}

	pm, ok := cparser.ParseAndValidate(srep.Message())
	if !ok {
		// witnessed in ParseAndValidate
		return false
	}

	// error/cancellation
	if slices.Contains(pm.Flags, "error") ||
	   slices.Contains(pm.Flags, "cancel") {
		// witnessed in Incoming response
		return false
	}

	return true
}

func StatePersist(key string, node string, body string) bool {

	// setup
	cmd := "dev.sporeos.SPORE.state.persist"
	handle := makeHandle()
	raw := fmt.Sprintf("%s ~%s %s %s", cmd, handle, out.Pair("key", key), out.Pair("body", body))

	// send & receive
	sreq := sync_event.Request(raw, "dev.sporeos.SPORE")
	event.Dispatch().SynchronizedRequest.Notify(sreq)
	srep := sreq.Response()
	if srep == nil {
		witness.Error(error.Missing, error.Spore, "missing response")
		return false
	}

	pm, ok := cparser.ParseAndValidate(srep.Message())
	if !ok {
		// witnessed in ParseAndValidate
		return false
	}

	if slices.Contains(pm.Flags, "error") ||
	   slices.Contains(pm.Flags, "cancel") {
		witness.Error(error.Generic, error.Spore, "error in response")
		return false
	}

	return true
}

func StateRetrieve(key string, node string) (string, bool, bool) {

	// setup
	cmd := "dev.sporeos.SPORE.state.retrieve"
	handle := makeHandle()
	raw := fmt.Sprintf("%s ~%s %s", cmd, handle, out.Pair("key", key))

	// send & receive
	sreq := sync_event.Request(raw, "dev.sporeos.SPORE")
	event.Dispatch().SynchronizedRequest.Notify(sreq)
	srep := sreq.Response()
	if srep == nil {
		witness.Error(error.Missing, error.Spore, "missing response")
		return "", false, false
	}

	pm, ok := cparser.ParseAndValidate(srep.Message())
	if !ok {
		// witnessed in ParseAndValidate
		return "", false, false
	}

	if slices.Contains(pm.Flags, "error") ||
	   slices.Contains(pm.Flags, "cancelled") {
		witness.Error(error.Generic, error.Spore, "error in response")
		return "", false, false
	}

	if slices.Contains(pm.Flags, "empty") {
		return "", false, true
	}
	body, ok := pm.Args["body"]
	if !ok {
		witness.Error(error.Missing, error.Spore, "missing body")
		return "", false, false
	}

	return body, true, true
}

func RequestPermission(node, cap string) (string, bool) {

	// setup
	cmd := "dev.sporeos.SPORE.permission.request"
	handle := makeHandle()
	raw := fmt.Sprintf("%s ~%s capability=%s", cmd, handle, cap)

	// send & receive
	sreq := sync_event.Request(raw, fmt.Sprintf("dev.sporeos.SPORE:%s", node))
	event.Dispatch().SynchronizedRequest.Notify(sreq)
	srep := sreq.Response()
	if srep == nil {
		witness.Error(error.Missing, error.Spore, "missing response")
		return "", false
	}

	pm, ok := cparser.ParseAndValidate(srep.Message())
	if !ok {
		// witnessed in ParseAndValidate
		return "", false
	}

	if slices.Contains(pm.Flags, "error") ||
	   slices.Contains(pm.Flags, "cancelled") {
		witness.Error(error.Generic, error.Spore, "cancelled")
		return "", false
	}

	if slices.Contains(pm.Flags, "no") {
		witness.Spore("permission denied")
		return "", false
	}

	token, ok := pm.Args["permission.token"]
	if !ok {
		witness.Error(error.Missing, error.Spore, "missing token")
		return "", false
	}

	return token, true
}

func GrantPermission(node, cap string, soft bool) bool {
	// setup
	cmd := "dev.sporeos.SPORE.permission.grant"
	handle := makeHandle()
	raw := fmt.Sprintf("%s ~%s %s %s", cmd, handle, out.Pair("node", node), out.Pair("capability", cap))
	if soft {
		raw += " soft"
	}

	// send & receive
	sreq := sync_event.Request(raw, "dev.sporeos.SPORE")
	event.Dispatch().SynchronizedRequest.Notify(sreq)
	srep := sreq.Response()
	if srep == nil {
		witness.Error(error.Missing, error.Spore, "missing response")
		return false
	}

	pm, ok := cparser.ParseAndValidate(srep.Message())
	if !ok {
		// witnessed in ParseAndValidate
		return false
	}

	if slices.Contains(pm.Flags, "error") ||
		slices.Contains(pm.Flags, "cancelled") {
		witness.Error(error.Generic, error.Spore, "permission grant failed")
		return false
	}

	return true
}

func RevokePermission(node, cap string, soft bool) bool {
	// setup
	cmd := "dev.sporeos.SPORE.permission.revoke"
	handle := makeHandle()
	raw := fmt.Sprintf("%s ~%s %s %s", cmd, handle, out.Pair("node", node), out.Pair("capability", cap))
	if soft {
		raw += " soft"
	}

	// send & receive
	sreq := sync_event.Request(raw, "dev.sporeos.SPORE")
	event.Dispatch().SynchronizedRequest.Notify(sreq)
	srep := sreq.Response()
	if srep == nil {
		witness.Error(error.Missing, error.Spore, "missing response")
		return false
	}

	pm, ok := cparser.ParseAndValidate(srep.Message())
	if !ok {
		// witnessed in ParseAndValidate
		return false
	}

	if slices.Contains(pm.Flags, "error") ||
		slices.Contains(pm.Flags, "cancelled") {
		witness.Error(error.Generic, error.Spore, "permission revoke failed")
		return false
	}

	return true
}

//
//
// private
// helper
//

var index atomic.Int64
func makeHandle() string {
	return fmt.Sprintf("spore-%d", index.Add(1))
}