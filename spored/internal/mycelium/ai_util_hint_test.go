package mycelium

import (
	"spored/internal/base"
	"spored/internal/event"
	hint_event "spored/internal/event/hint"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	"spored/internal/manifest"
	"spored/internal/node/role_node"
	"spored/internal/utilities/out"
	"strings"
	"testing"
)

func TestShapeHintRequest(t *testing.T) {
	tests := []struct {
		name string
		wire string
		want hintRequest
	}{
		{
			name: "protocol example",
			wire: `? example.guide sta ~h1 cwd="/work"`,
			want: hintRequest{
				body:      "example.guide sta",
				lastStage: "example.guide sta",
				handle:    "h1",
				cwdField:  `cwd="/work"`,
			},
		},
		{
			name: "metadata before final stage",
			wire: `? first ~h1 cwd="/work tree" | final "a | ~literal cwd=/literal" [x | y]`,
			want: hintRequest{
				body:      `first | final "a | ~literal cwd=/literal" [x | y]`,
				lastStage: `final "a | ~literal cwd=/literal" [x | y]`,
				handle:    "h1",
				cwdField:  `cwd="/work tree"`,
			},
		},
		{
			name: "unfinished pipeline",
			wire: `? first ~h1 |`,
			want: hintRequest{body: "first |", handle: "h1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := shapeHintRequest(tt.wire)
			if !ok || got != tt.want {
				t.Fatalf("shapeHintRequest(%q) = %+v, %t; want %+v, true", tt.wire, got, ok, tt.want)
			}
		})
	}
}

func TestShapeHintRequestRejectsMalformedMetadata(t *testing.T) {
	event.Init()

	for _, wire := range []string{
		`example.guide sta ~h1`,
		`? example.guide "~not-a-handle"`,
		`? example.guide ~bad:handle`,
		`? example.guide ~bad<<`,
		`? example.guide ~h1 cwd="unterminated`,
	} {
		if got, ok := shapeHintRequest(wire); ok {
			t.Errorf("shapeHintRequest(%q) = %+v, true; want rejection", wire, got)
		}
	}
}

func TestOnMessageShapesHintBeforeShortening(t *testing.T) {
	event.Init()
	subscriber := &extractionWitnessSubscriber{Base: base.New()}
	event.Subscribe(subscriber)
	defer event.Unsubscribe(subscriber)

	New().OnMessage(message_event.Raw(`? first | final ~h1 cwd="/work"`, "caller"))
	for _, ctx := range subscriber.events {
		if strings.Contains(ctx.Message(), "shortened to: ? final") {
			if strings.Contains(ctx.Message(), "~h1") || strings.Contains(ctx.Message(), "cwd=") {
				t.Fatalf("shortened hint includes request metadata: %s", ctx.Message())
			}
			return
		}
	}
	t.Fatal("no witness event for shortened hint")
}

type hintEventProbe struct {
	*base.Base
	ctx       hint_event.IHintContext
	hints     []out.IOut
	responses []message_event.IResponseContext
}

func (p *hintEventProbe) OnHint(ctx hint_event.IHintContext) {
	p.ctx = ctx
	for _, hint := range p.hints {
		ctx.AppendHint(hint)
	}
}

func (p *hintEventProbe) Ids() []string { return []string{"caller"} }

func (p *hintEventProbe) OnResponse(ctx message_event.IResponseContext) {
	p.responses = append(p.responses, ctx)
	ctx.Handled()
}

func TestOnMessageSendsHintReply(t *testing.T) {
	event.Init()
	m := New()
	probe := &hintEventProbe{
		Base:  base.New(),
		hints: []out.IOut{out.Pair("completion", "example.guide"), out.Pair("description", "Check status")},
	}
	event.Subscribe(probe)
	defer event.Unsubscribe(probe)

	m.OnMessage(message_event.Raw(`? guide ~h1`, "caller"))
	if len(probe.responses) != 1 {
		t.Fatalf("got %d responses, want 1", len(probe.responses))
	}
	res := probe.responses[0]
	if res.Message() != `~h1:hint completion="example.guide" description="Check status" ok` ||
		res.Handle() != "h1" || res.Origin() != "dev.sporeos.SPORE" || res.Destination() != "caller" {
		t.Fatalf("unexpected hint reply: %q, handle %q, origin %q, destination %q",
			res.Message(), res.Handle(), res.Origin(), res.Destination())
	}

	probe.hints = nil
	m.OnMessage(message_event.Raw(`? guide | ~h1`, "caller"))
	if len(probe.responses) != 2 || probe.responses[1].Message() != "~h1:hint ok" {
		t.Fatalf("expected one empty hint reply on handle reuse, got %v", probe.responses)
	}
}

func TestOnMessageCollectsManifestHints(t *testing.T) {
	event.Init()
	m := New()
	m.Open()
	defer m.Close()
	probe := &hintEventProbe{Base: base.New()}
	event.Subscribe(probe)
	defer event.Unsubscribe(probe)

	for _, man := range []*manifest.Manifest{
		{
			ID: "example.guide", Name: "Guide", Description: "Guide tools",
			Api: []manifest.Command{
				{
					Name: "status", Description: "Check status", Usage: []string{`status path="my path"`},
					Inputs: &[]manifest.Input{
						{Name: "path", Type: "string", Required: true},
						{Name: "verbose", Type: "flag"},
					},
				},
				{Name: "start"},
				{Name: "help"},
			},
		},
		{ID: "example.other", Api: []manifest.Command{{Name: "status"}}},
	} {
		handler := role_node.Hint()
		handler.Open(man)
		defer handler.Close()
		event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
	}

	const status = `capability="example.guide.status" description="Check status" usage=["status path=\"my path\""] required=["path="]`
	for _, tt := range []struct{ wire, want string }{
		{`? gui ~h1`, `suggestions=["example.guide", "example.guide.help", "example.guide.start", "example.guide.status"]`},
		{`? sta ~h1`, `suggestions=["example.guide.start", "example.guide.status", "example.other.status"]`},
		{`? example.guide ~h1`, `node="example.guide" name="Guide" description="Guide tools" suggestions=["example.guide.help", "example.guide.start", "example.guide.status"]`},
		{`? first | guide.status ~h1`, status + ` suggestions=["path=", "verbose"]`},
		{`? example.guide status pa ~h1`, status + ` suggestions=["path="]`},
		{`? guide.status path="my path" ver ~h1`, status + ` suggestions=["verbose"]`},
		{`? ~h1 guide.status path="my ver`, status},
		{`? example.guide sta ~h1`, `suggestions=["example.guide.start", "example.guide.status"]`},
		{`? example.guide typo ~h1`, `suggestions=["example.guide.help", "example.guide.start", "example.guide.status"]`},
	} {
		probe.responses = nil
		m.OnMessage(message_event.Raw(tt.wire, "caller"))
		if len(probe.responses) != 1 {
			t.Fatalf("hint for %q returned %d responses, want 1", tt.wire, len(probe.responses))
		}
		if got, want := probe.responses[0].Message(), "~h1:hint "+tt.want+" ok"; got != want {
			t.Errorf("hint for %q = %q, want %q", tt.wire, got, want)
		}
	}
}

func TestOnMessageListsNodesForBlankHint(t *testing.T) {
	event.Init()
	m := New()
	m.Open()
	defer m.Close()
	probe := &hintEventProbe{Base: base.New()}
	event.Subscribe(probe)
	defer event.Unsubscribe(probe)

	checkBlank := func(want string) {
		t.Helper()
		probe.responses = nil
		m.OnMessage(message_event.Raw(`? ~h1 cwd="/work"`, "caller"))
		if len(probe.responses) != 1 || probe.responses[0].Message() != want {
			t.Fatalf("blank hint responses = %v, want %q", probe.responses, want)
		}
		if probe.ctx != nil {
			t.Fatal("blank hint unexpectedly dispatched a hint event")
		}
	}
	checkBlank(`~h1:hint nodes=[] ok`)

	z := manifest_event.New(&manifest.Manifest{ID: "example.z"})
	a := manifest_event.New(&manifest.Manifest{ID: "example.a"})
	event.Dispatch().ManifestAnnouncement.Notify(z)
	event.Dispatch().ManifestAnnouncement.Notify(a)
	checkBlank(`~h1:hint nodes=["example.a", "example.z"] ok`)

	event.Dispatch().ManifestWithdrawal.Notify(z)
	checkBlank(`~h1:hint nodes=["example.a"] ok`)
}

func TestOnMessageDispatchesHintWithRelevantNode(t *testing.T) {
	event.Init()
	m := New()
	m.Open()
	defer m.Close()
	probe := &hintEventProbe{Base: base.New()}
	event.Subscribe(probe)
	defer event.Unsubscribe(probe)

	guide := manifest_event.New(&manifest.Manifest{
		ID: "example.guide", Api: []manifest.Command{{Name: "status"}},
	})
	event.Dispatch().ManifestAnnouncement.Notify(guide)
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(&manifest.Manifest{
		ID: "example.other", Api: []manifest.Command{{Name: "status"}},
	}))

	for _, tt := range []struct {
		wire, wantNode, wantStage, wantCwd string
	}{
		{`? first | example.guide sta ~h1 cwd="/work tree"`, "example.guide", "example.guide sta", "/work tree"},
		{`? guide.status ~h1`, "example.guide", "guide.status", ""},
		{`? status ~h1`, "", "status", ""},
		{`? example.gui ~h1`, "", "example.gui", ""},
		{`? first | ~h1`, "", "", ""},
	} {
		probe.ctx = nil
		m.OnMessage(message_event.Raw(tt.wire, "caller"))
		if ctx := probe.ctx; ctx == nil || ctx.NodeID() != tt.wantNode ||
			ctx.LastStage() != tt.wantStage || ctx.Cwd() != tt.wantCwd {
			t.Errorf("hint for %q = %+v; want node %q, stage %q, cwd %q", tt.wire, ctx, tt.wantNode, tt.wantStage, tt.wantCwd)
		}
	}

	event.Dispatch().ManifestWithdrawal.Notify(guide)
	probe.ctx = nil
	m.OnMessage(message_event.Raw(`? example.guide ~h1`, "caller"))
	if probe.ctx == nil || probe.ctx.NodeID() != "" {
		t.Fatalf("hint after withdrawal = %+v; want no resolved node", probe.ctx)
	}
}

func TestHintResolutionUsesOnlyHintMapManifests(t *testing.T) {
	m := New()
	guide := manifest_event.New(&manifest.Manifest{
		ID: "example.guide", Api: []manifest.Command{{Name: "status"}},
	})
	m.commands.OnManifestAnnouncement(guide)

	check := func(subject, want string) {
		t.Helper()
		if got := m.getRelevantNodeID(subject); got != want {
			t.Fatalf("resolve %q = %q, want %q", subject, got, want)
		}
	}
	check("guide.status", "")
	m.hints.OnManifestAnnouncement(guide)
	check("guide.status", "example.guide")
	m.hints.OnManifestAnnouncement(manifest_event.New(&manifest.Manifest{
		ID: "example.guide", Api: []manifest.Command{{Name: "help"}},
	}))
	check("guide.status", "")
	check("guide.help", "example.guide")
	m.hints.OnManifestWithdrawal(guide)
	check("guide.help", "")
}
