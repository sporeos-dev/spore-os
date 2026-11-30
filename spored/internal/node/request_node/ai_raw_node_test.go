package request_node

import (
	"spored/internal/event"
	message_event "spored/internal/event/message"
	"spored/internal/manifest"
	"testing"
)

type rawTestWriter struct {
	messages chan string
}

func (w *rawTestWriter) WriteMessage(message string) {
	w.messages <- message
}

func TestRawRoleRegistersNodeAddressForDelivery(t *testing.T) {
	event.Init()
	raw := New()
	raw.Open(&manifest.Manifest{ID: "example.git", Roles: []string{"raw"}})
	t.Cleanup(raw.Close)
	writer := &rawTestWriter{messages: make(chan string, 1)}
	raw.Connect(writer)

	event.Dispatch().Request.Notify(message_event.Request(
		`example.git raw="status" ~h1`, "caller", "example.git", "example.git", "h1"))
	select {
	case got := <-writer.messages:
		if got != `example.git raw="status" ~h1 cast=caller` {
			t.Fatalf("delivered request = %q", got)
		}
	default:
		t.Fatal("raw request was not delivered to the node")
	}
}
