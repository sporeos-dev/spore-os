package mycelium

import (
	"fmt"
	"slices"
	"spored/internal/cparser"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	"spored/internal/node/guard_node"
	"strings"
	"testing"
	"time"
)

type guardTestWriter chan string

func (w guardTestWriter) WriteMessage(raw string) { w <- raw }

func guardTestNode(t *testing.T, id string, connected bool) (*manifest.Manifest, guardTestWriter) {
	t.Helper()
	man := manifest.Empty("", "")
	if err := man.LoadContent("id: " + id + "\nguards: [target.write]\n"); err != nil {
		t.Fatal(err)
	}
	handler := guard_node.New()
	handler.Open(man.ID)
	t.Cleanup(handler.Close)
	output := make(guardTestWriter, 2)
	if connected {
		handler.Connect(output)
	}
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
	return man, output
}

func guardTestCheck(t *testing.T, writes guardTestWriter) cparser.ParsedMessage {
	t.Helper()
	select {
	case raw := <-writes:
		frame, ok := cparser.ParseAndValidate(raw)
		if !ok || frame.Type != cparser.TypeGuard || frame.Command != "target.write" || !strings.HasPrefix(frame.Handle, "guard-") {
			t.Fatalf("unexpected guard frame %q", raw)
		}
		return frame
	case <-time.After(3 * time.Second):
		t.Fatal("guard was not called")
		return cparser.ParsedMessage{}
	}
}

func guardTestVerdict(m *Mycelium, provider, handle string, allow bool) {
	m.OnMessage(message_event.Raw(fmt.Sprintf("~%s:target.write ok allowed=%t", handle, allow), provider))
}

func TestGuardRequiresEveryVerdictBeforeDelivery(t *testing.T) {
	m, target := setupPipeTest(t, func(ctx message_event.IRequestContext) string {
		return fmt.Sprintf("~%s:target.write ok", ctx.Handle())
	})
	_, last := guardTestNode(t, "guard.last", true)
	_, first := guardTestNode(t, "guard.first", true)
	const raw = `write path="/my notes" ~original recursive permission.token=secret request.permission`
	for _, allow := range []bool{false, true} {
		m.OnMessage(message_event.Raw(raw, "caller"))
		a := guardTestCheck(t, first)
		if a.Handle == "original" || a.Args["path"] != "/my notes" || a.Args["cast"] != "caller" ||
			!slices.Contains(a.Flags, "recursive") || slices.Contains(a.Flags, "request.permission") {
			t.Fatalf("unexpected check: %#v", a)
		}
		if _, present := a.Args["permission.token"]; present {
			t.Fatal("permission token reached the guard")
		}
		guardTestVerdict(m, "guard.first", a.Handle, true)
		b := guardTestCheck(t, last)
		if b.Handle == a.Handle {
			t.Fatal("guards shared a check handle")
		}
		select {
		case <-target.calls:
			t.Fatal("target received the request before the last verdict")
		default:
		}
		guardTestVerdict(m, "guard.last", b.Handle, allow)
		reply := pipeResult(t, target)
		if reply.Handle() != "original" || strings.Contains(reply.Message(), "NotPermitted.Policy") == allow {
			t.Fatalf("allow=%t, reply=%q", allow, reply.Message())
		}
		if allow {
			if call := pipeCall(t, target); call.Handle() != "original" || call.Command() != "target.write" {
				t.Fatalf("unexpected target delivery: %q", call.Message())
			}
		} else {
			select {
			case <-target.calls:
				t.Fatal("target received a denied request")
			default:
			}
		}
	}
}

func TestGuardOfflineUntilWithdrawn(t *testing.T) {
	m, target := setupPipeTest(t, func(ctx message_event.IRequestContext) string {
		return fmt.Sprintf("~%s:target.write ok", ctx.Handle())
	})
	man, _ := guardTestNode(t, "guard.offline", false)
	check := func() message_event.IResponseContext {
		req := sync_event.Request("write ~original", "caller")
		m.OnSynchronizedRequest(req)
		return req.Response()
	}
	if reply := check(); reply == nil || !strings.Contains(reply.Message(), "NotPermitted.Policy") {
		t.Fatalf("offline guard reply = %v", reply)
	}
	select {
	case <-target.calls:
		t.Fatal("target received a request while the guard was offline")
	default:
	}
	event.Dispatch().ManifestWithdrawal.Notify(manifest_event.New(man))
	if reply := check(); reply == nil || reply.Message() != "~original:target.write ok" {
		t.Fatalf("reply after withdrawal = %v", reply)
	}
	pipeCall(t, target)
}
