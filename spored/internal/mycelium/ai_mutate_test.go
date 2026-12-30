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
	"spored/internal/node/mutate_node"
	"strings"
	"testing"
	"time"
)

type mutateTestWriter chan string

func (w mutateTestWriter) WriteMessage(raw string) { w <- raw }

func mutateTestNode(t *testing.T, id string) (*manifest.Manifest, *mutate_node.MutateHandler, mutateTestWriter) {
	t.Helper()
	man := manifest.Empty("", "")
	if err := man.LoadContent("id: " + id + "\nmutates: [target.write]\n"); err != nil {
		t.Fatal(err)
	}
	handler := mutate_node.New()
	handler.Open(man.ID)
	t.Cleanup(handler.Close)
	output := make(mutateTestWriter, 2)
	handler.Connect(output)
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
	return man, handler, output
}

func readMutation(t *testing.T, output mutateTestWriter) cparser.ParsedMessage {
	t.Helper()
	select {
	case raw := <-output:
		frame, ok := cparser.ParseAndValidate(raw)
		if !ok || frame.Type != cparser.TypeMutate || frame.Command != "target.write" || !strings.HasPrefix(frame.Handle, "mutate-") {
			t.Fatalf("unexpected mutation frame %q", raw)
		}
		return frame
	case <-time.After(3 * time.Second):
		t.Fatal("mutator was not called")
		return cparser.ParsedMessage{}
	}
}

func TestMutateAppliesPatchBeforeGuardAndDelivery(t *testing.T) {
	m, target := setupPipeTest(t, func(ctx message_event.IRequestContext) string {
		return fmt.Sprintf("~%s:target.write ok", ctx.Handle())
	})
	man, _, output := mutateTestNode(t, "mutator")
	_, guard := guardTestNode(t, "guard", true)
	const raw = `write path="original path" data=[{label: "keep this"}] ~original recursive permission.token=secret`
	m.OnMessage(message_event.Raw(raw, "caller:unauthorized"))
	if reply := pipeResult(t, target); !strings.Contains(reply.Message(), "NotPermitted.Mycelium") {
		t.Fatalf("unauthorized reply = %q", reply.Message())
	}
	select {
	case <-output:
		t.Fatal("unauthorized request reached the mutator")
	default:
	}

	m.OnMessage(message_event.Raw(raw, "caller"))
	apply := readMutation(t, output)
	_, hasToken := apply.Args["permission.token"]
	if apply.Args["path"] != "original path" || apply.Args["cast"] != "caller" ||
		hasToken || !slices.Contains(apply.Flags, "recursive") {
		t.Fatalf("unexpected mutation input: %#v", apply)
	}
	m.OnMessage(message_event.Raw(`~`+apply.Handle+`:target.write ok path="normalized path" added=[one, two]`, man.ID))
	check := guardTestCheck(t, guard)
	if check.Args["path"] != "normalized path" || check.Args["data"] != apply.Args["data"] ||
		check.Args["added"] != "[one, two]" || !slices.Contains(check.Flags, "recursive") {
		t.Fatalf("guard did not see the patched request: %#v", check)
	}
	guardTestVerdict(m, "guard", check.Handle, true)
	call := pipeCall(t, target)
	if call.Handle() != "original" || call.Node() != "target" || call.Cast() != "caller" ||
		call.Message() != `write path="normalized path" data=[{label: "keep this"}] ~original recursive permission.token=secret added=[one, two]` {
		t.Fatalf("unexpected target delivery: %q", call.Message())
	}
	if reply := pipeResult(t, target); reply.Handle() != "original" {
		t.Fatalf("unexpected caller reply: %q", reply.Message())
	}
}

func TestMutateBlocksConflictAndOfflineProvider(t *testing.T) {
	m, target := setupPipeTest(t, func(ctx message_event.IRequestContext) string {
		return fmt.Sprintf("~%s:target.write ok", ctx.Handle())
	})
	_, survivor, output := mutateTestNode(t, "mutator.first")
	other, _, otherOutput := mutateTestNode(t, "mutator.second")
	check := func(code string) {
		t.Helper()
		req := sync_event.Request("write ~original", "caller")
		m.OnSynchronizedRequest(req)
		if reply := req.Response(); reply == nil || !strings.Contains(reply.Message(), "code="+code) {
			t.Fatalf("want %s, got %v", code, reply)
		}
		select {
		case <-target.calls:
			t.Fatal("target received a blocked request")
		case <-output:
			t.Fatal("first mutator received a blocked request")
		case <-otherOutput:
			t.Fatal("second mutator received a blocked request")
		default:
		}
	}
	check("Collision.Policy")
	event.Dispatch().ManifestWithdrawal.Notify(manifest_event.New(other))
	survivor.Disconnect()
	check("NotPermitted.Policy")

	survivor.Connect(output)
	req := sync_event.Request("write ~original", "caller")
	done := make(chan message_event.IResponseContext, 1)
	go func() {
		m.OnSynchronizedRequest(req)
		done <- req.Response()
	}()
	apply := readMutation(t, output)
	m.OnMessage(message_event.Raw("~"+apply.Handle+":target.write ok", "mutator.first"))
	select {
	case reply := <-done:
		if reply == nil || reply.Message() != "~original:target.write ok" {
			t.Fatalf("unexpected reply after conflict resolved: %v", reply)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("synchronized request did not complete")
	}
	if call := pipeCall(t, target); call.Message() != "write ~original" {
		t.Fatalf("empty patch changed request: %q", call.Message())
	}
}

func TestMutateRejectsReservedPatchArgument(t *testing.T) {
	m, target := setupPipeTest(t, func(ctx message_event.IRequestContext) string {
		return fmt.Sprintf("~%s:target.write ok", ctx.Handle())
	})
	man, _, output := mutateTestNode(t, "mutator")
	m.OnMessage(message_event.Raw("write ~original", "caller"))
	apply := readMutation(t, output)
	m.OnMessage(message_event.Raw("~"+apply.Handle+":target.write ok permission.token=spoofed", man.ID))
	if reply := pipeResult(t, target); !strings.Contains(reply.Message(), "NotPermitted.Policy") {
		t.Fatalf("unexpected reply to invalid patch: %q", reply.Message())
	}
	select {
	case <-target.calls:
		t.Fatal("target received a request with an invalid patch")
	default:
	}
}
