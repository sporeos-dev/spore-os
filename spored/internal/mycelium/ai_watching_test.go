package mycelium

import (
	"slices"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	"spored/internal/manifest"
	"spored/internal/node/response_node"
	"testing"
)

type watchTestWriter struct {
	messages []string
}

func (w *watchTestWriter) WriteMessage(raw string) {
	w.messages = append(w.messages, raw)
}

func (w *watchTestWriter) expect(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(w.messages, want) {
		t.Fatalf("messages = %q, want %q", w.messages, want)
	}
	w.messages = nil
}

func watchTestNode(t *testing.T, man *manifest.Manifest) (*response_node.ResponseHandler, *watchTestWriter) {
	t.Helper()
	handler := response_node.New()
	writer := &watchTestWriter{}
	handler.Open(man)
	t.Cleanup(handler.Close)
	handler.Connect(writer)
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
	return handler, writer
}

func watchTestSetup(t *testing.T) (*watchTestWriter, *response_node.ResponseHandler, *watchTestWriter) {
	t.Helper()
	event.Init()
	m := New()
	m.Open()
	t.Cleanup(m.Close)
	_, caller := watchTestNode(t, &manifest.Manifest{ID: "caller", Trust: manifest.System})
	providerManifest := manifest.Empty("", "")
	if err := providerManifest.LoadContent(`id: com.example.provider
api:
  - name: ping
watches:
  - name: filesystem.changes
    risk: personal
  - name: clock.alarm
    risk: benign
  - name: internal
    risk: protected
`); err != nil {
		t.Fatal(err)
	}
	handler, provider := watchTestNode(t, providerManifest)
	return caller, handler, provider
}

func TestWatchLifecycle(t *testing.T) {
	caller, _, provider := watchTestSetup(t)
	send := func(origin, raw string) { event.Dispatch().Message.Notify(message_event.Raw(raw, origin)) }
	const node = "com.example.provider"

	send("caller", `watch attach filesystem.changes path="/notes and drafts" ~file`)
	provider.expect(t, `watch attach filesystem.changes path="/notes and drafts" cast="caller" ~file`)
	send(node, `watch emit ~file change=early`)
	send("stranger", `~file:filesystem.changes ok`)
	caller.expect(t)

	send(node, `~file:filesystem.changes ok`)
	caller.expect(t, `~file:filesystem.changes ok capture=com.example.provider`)
	send("caller", `ping ~file`)
	caller.expect(t, `~file:ping error code=Collision.Mycelium what="handle collision" capture=dev.sporeos.SPORE`)
	send("stranger", `watch emit ~file change=fake`)
	send("stranger", `watch detach ~file`)
	send(node, `watch emit ~file change=modified`)
	caller.expect(t, `watch emit ~file change=modified`)
	provider.expect(t)

	send("caller", `watch detach ~file`)
	provider.expect(t, `watch detach ~file`)
	send(node, `watch end ~file detached`)
	send(node, `watch emit ~file change=late`)
	caller.expect(t, `watch end ~file detached`)

	send("caller", `watch attach clock.alarm at="08:00" ~file`)
	provider.expect(t, `watch attach clock.alarm at="08:00" cast="caller" ~file`)
	send(node, `~file:clock.alarm ok`)
	send(node, `watch end ~file fired`)
	caller.expect(t, `~file:clock.alarm ok capture=com.example.provider`, `watch end ~file fired`)

	send("caller", `ping ~ordinary`)
	send("caller", `watch attach clock.alarm ~ordinary`)
	caller.expect(t, `~ordinary:clock.alarm error code=Collision.Mycelium what="handle collision" capture=dev.sporeos.SPORE`)
	provider.expect(t)
	send(node, `~ordinary:ping ok`)
	caller.expect(t, `~ordinary:ping ok capture=com.example.provider`)
}

func TestWatchAttachFailures(t *testing.T) {
	caller, handler, provider := watchTestSetup(t)
	send := func(origin, raw string) { event.Dispatch().Message.Notify(message_event.Raw(raw, origin)) }
	const node = "com.example.provider"

	send("caller", `watch attach internal ~alarm`)
	caller.expect(t, `~alarm:internal error code=NotPermitted.Mycelium what="not allowed" capture=dev.sporeos.SPORE`)
	provider.expect(t)

	handler.Disconnect()
	send("caller", `watch attach clock.alarm ~alarm`)
	caller.expect(t, `~alarm:clock.alarm error code=ConnectionFailure.Mycelium what="watch provider not connected" capture=dev.sporeos.SPORE`)
	handler.Connect(provider)

	send("caller", `watch attach clock.alarm ~alarm`)
	provider.expect(t, `watch attach clock.alarm cast="caller" ~alarm`)
	send(node, `~alarm:clock.alarm error code=Denied what="unavailable"`)
	caller.expect(t, `~alarm:clock.alarm error code=Denied what="unavailable" capture=com.example.provider`)

	send("caller", `watch attach clock.alarm ~alarm`)
	provider.expect(t, `watch attach clock.alarm cast="caller" ~alarm`)
}
