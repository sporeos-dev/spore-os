package persist

import (
	"fmt"
	"os"
	"path/filepath"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	"spored/internal/mycelium"
	"strings"
	"testing"
	"time"
)

type responseCapture struct {
	*base.Base
	messages chan string
}

type storedGrantEndpoint struct {
	*base.Base
}

func (e *storedGrantEndpoint) Api() []string { return []string{"target.read"} }

func (e *storedGrantEndpoint) OnRequest(ctx message_event.IRequestContext) {
	raw := fmt.Sprintf("~%s:%s ok", ctx.Handle(), ctx.Command())
	event.Dispatch().Message.Notify(message_event.Raw(raw, "target"))
}

func TestPermissionStatePersistsAcrossMyceliumRestart(t *testing.T) {
	event.Init()
	storage := New()
	storage.dataDirectory = t.TempDir()
	storage.Open()
	t.Cleanup(storage.Close)
	endpoint := &storedGrantEndpoint{Base: base.New()}
	event.Subscribe(endpoint)
	t.Cleanup(func() { event.Unsubscribe(endpoint) })

	announce := func() {
		for _, man := range []*manifest.Manifest{
			{ID: "dev.sporeos.SPORE", Trust: manifest.System, Api: []manifest.Command{
				{Name: "state.persist"}, {Name: "state.retrieve"}, {Name: "permission.grant"}, {Name: "permission.revoke"},
			}},
			{ID: "target", Api: []manifest.Command{{Name: "read"}}},
		} {
			event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
		}
	}
	request := func(m *mycelium.Mycelium, raw, origin string) string {
		req := sync_event.Request(raw, origin)
		m.OnSynchronizedRequest(req)
		if req.Response() == nil {
			t.Fatal("request did not respond")
		}
		return req.Response().Message()
	}

	first := mycelium.New()
	first.Open()
	announce()
	if !first.Load() {
		t.Fatal("could not load missing permissions")
	}
	grant := "dev.sporeos.SPORE.permission.grant ~g node=caller capability=target.read"
	if got := request(first, grant, "dev.sporeos.SPORE"); !strings.Contains(got, " ok") {
		t.Fatalf("grant response = %q", got)
	}
	first.Close()

	second := mycelium.New()
	second.Open()
	t.Cleanup(second.Close)
	announce()
	if !second.Load() {
		t.Fatal("could not reload permissions")
	}
	if got := request(second, "target.read ~r", "caller"); !strings.Contains(got, " ok") {
		t.Fatalf("reloaded grant response = %q", got)
	}
	revoke := "dev.sporeos.SPORE.permission.revoke ~v node=caller capability=target.read"
	if got := request(second, revoke, "dev.sporeos.SPORE"); !strings.Contains(got, " ok") {
		t.Fatalf("revoke response = %q", got)
	}
	if got := request(second, "target.read ~r", "caller"); !strings.Contains(got, "NotPermitted.Mycelium") {
		t.Fatalf("revoked grant response = %q", got)
	}
}

func TestRetrieveDistinguishesMissingFromReadFailure(t *testing.T) {
	event.Init()
	storage := New()
	storage.dataDirectory = t.TempDir()
	storage.Open()
	t.Cleanup(storage.Close)
	capture := &responseCapture{Base: base.New(), messages: make(chan string, 1)}
	event.Subscribe(capture)
	t.Cleanup(func() { event.Unsubscribe(capture) })

	command := "dev.sporeos.SPORE.state.retrieve"
	get := func() string {
		storage.OnRequest(message_event.Request("state.retrieve key=config ~h", "caller", command, "dev.sporeos.SPORE", "h"))
		select {
		case raw := <-capture.messages:
			return raw
		case <-time.After(time.Second):
			t.Fatal("retrieve did not respond")
			return ""
		}
	}
	if raw := get(); !strings.Contains(raw, "ok empty") {
		t.Fatalf("missing response = %q", raw)
	}
	if err := os.Mkdir(filepath.Join(storage.dataDirectory, "caller.config.persist"), 0700); err != nil {
		t.Fatal(err)
	}
	if raw := get(); !strings.Contains(raw, " error ") {
		t.Fatalf("read failure response = %q", raw)
	}
}

func (c *responseCapture) OnMessage(ctx message_event.IMessageContext) {
	c.messages <- ctx.Message()
}

func TestRetrieveResponsePreservesBody(t *testing.T) {
	event.Init()
	storage := New()
	storage.dataDirectory = t.TempDir()
	storage.Open()
	defer storage.Close()
	capture := &responseCapture{Base: base.New(), messages: make(chan string, 1)}
	event.Subscribe(capture)
	defer event.Unsubscribe(capture)

	const command = "dev.sporeos.SPORE.state.retrieve"
	tests := []struct {
		name string
		body string
	}{
		{"empty", ""},
		{"quoted characters", "a \"quote\" \\path\tvalue\r"},
		{"multiline", "first line\nsecond line"},
		{"boundary newlines", "\nfirst line\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(storage.dataDirectory, "test.node.config.persist")
			if err := os.WriteFile(path, []byte(tt.body), 0600); err != nil {
				t.Fatal(err)
			}
			event.Dispatch().Request.Notify(message_event.Request(
				"state.retrieve key=config ~h1", "test.node", command, "dev.sporeos.SPORE", "h1"))

			var raw string
			select {
			case raw = <-capture.messages:
			case <-time.After(time.Second):
				t.Fatal("timed out waiting for retrieve response")
			}
			if strings.ContainsAny(raw, "\r\n") || !strings.HasPrefix(raw, "~h1:"+command+` ok body="`) {
				t.Fatalf("body is not a quoted value on one wire line: %q", raw)
			}

			parsed, ok := cparser.ParseAndValidate(raw)
			if !ok {
				t.Fatalf("response could not be parsed: %q", raw)
			}
			if got, exists := parsed.Args["body"]; !exists || got != tt.body {
				t.Errorf("body = %q (present %t), want %q", got, exists, tt.body)
			}
		})
	}
}
