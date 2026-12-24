package mycelium

import (
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	"spored/internal/manifest"
	"spored/internal/node/request_node"
	"spored/internal/node/role_node"
	"strings"
	"testing"
	"time"
)

type dynamicHintProbe struct {
	*base.Base
	requests chan string
	replies  chan message_event.IResponseContext
}

func (p *dynamicHintProbe) WriteMessage(raw string) { p.requests <- raw }
func (p *dynamicHintProbe) Ids() []string           { return []string{"example.guide"} }
func (p *dynamicHintProbe) OnResponse(ctx message_event.IResponseContext) {
	ctx.Handled()
	p.replies <- ctx
}

func TestDynamicHintUsesNormalProviderReply(t *testing.T) {
	event.Init()
	m := New()
	m.Open()
	defer m.Close()
	man := &manifest.Manifest{
		ID: "example.guide", Roles: []string{"hint"},
		Api: []manifest.Command{{Name: "status"}, {Name: "start"}},
	}
	hintHandler := role_node.Hint()
	hintHandler.Open(man)
	defer hintHandler.Close()
	provider := request_node.New()
	provider.Open(man)
	defer provider.Close()
	probe := &dynamicHintProbe{
		Base: base.New(), requests: make(chan string, 4), replies: make(chan message_event.IResponseContext, 4),
	}
	provider.Connect(probe)
	event.Subscribe(probe)
	defer event.Unsubscribe(probe)
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))

	send := func(raw string) {
		t.Helper()
		m.OnMessage(message_event.Raw(raw, man.ID))
	}
	reply := func() string {
		t.Helper()
		select {
		case res := <-probe.replies:
			return res.Message()
		case <-time.After(3 * time.Second):
			t.Fatal("no hint reply")
			return ""
		}
	}
	readProvider := func(callerHandle string) string {
		t.Helper()
		select {
		case raw := <-probe.requests:
			req, ok := cparser.ParseAndValidate(raw)
			if !ok || req.Handle == callerHandle || req.Command != "example.guide.hint" ||
				req.Args["body"] != "example.guide sta" || req.Args["cwd"] != "/work tree" ||
				req.Args["cast"] != "SPORE.hub:example.guide" {
				t.Fatalf("unexpected provider request: %q", raw)
			}
			return req.Handle
		case <-time.After(3 * time.Second):
			t.Fatal("no provider request")
			return ""
		}
	}

	send(`? example.guide sta ~h1 cwd="/work tree"`)
	internal := readProvider("h1")
	select {
	case res := <-probe.replies:
		t.Fatalf("reply before the provider answered: %q", res.Message())
	default:
	}
	send(`~` + internal + `:example.guide.hint suggestions=["example.guide.start", "remote, value"] ignored="not forwarded" ok`)
	if got := reply(); got != `~h1:hint suggestions=["example.guide.start", "example.guide.status", "remote, value"] ok` {
		t.Fatalf("merged hint = %q", got)
	}

	send(`? example.guide sta ~h2 cwd="/work tree"`)
	readProvider("h2")
	if got := reply(); got != `~h2:hint suggestions=["example.guide.start", "example.guide.status"] ok` {
		t.Fatalf("timeout fallback = %q", got)
	}

	send(`example.guide.hint body="direct" ~h3`)
	if got := reply(); !strings.HasPrefix(got, "~h3:example.guide.hint error code=Missing.Mycelium ") {
		t.Fatalf("direct provider call = %q, want rejection", got)
	}
	select {
	case raw := <-probe.requests:
		t.Fatalf("direct call reached provider: %q", raw)
	default:
	}
}
