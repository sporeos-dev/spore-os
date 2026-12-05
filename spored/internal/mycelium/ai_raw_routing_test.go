package mycelium

import (
	"fmt"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	"strings"
	"testing"
	"time"
)

type rawEndpoint struct {
	*base.Base
	calls     chan message_event.IRequestContext
	responses chan message_event.IResponseContext
}

func (e *rawEndpoint) Api() []string { return []string{"dev.sporeos.foundry.alias"} }
func (e *rawEndpoint) Ids() []string { return []string{"caller"} }

func (e *rawEndpoint) OnRequest(ctx message_event.IRequestContext) {
	e.calls <- ctx
	event.Dispatch().Message.Notify(message_event.Raw(
		fmt.Sprintf("~%s:%s raw=\"done\" ok", ctx.Handle(), ctx.Command()), ctx.Node()))
}

func (e *rawEndpoint) OnResponse(ctx message_event.IResponseContext) {
	e.responses <- ctx
}

func setupRawTest(t *testing.T) (*Mycelium, *rawEndpoint) {
	t.Helper()
	event.Init()
	m := newTestMycelium(t)
	m.Open()
	endpoint := &rawEndpoint{
		Base: base.New(), calls: make(chan message_event.IRequestContext, 4),
		responses: make(chan message_event.IResponseContext, 4),
	}
	event.Subscribe(endpoint)
	t.Cleanup(func() {
		event.Unsubscribe(endpoint)
		m.Close()
	})
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(&manifest.Manifest{
		ID: "dev.sporeos.foundry.alias", Roles: []string{"raw"},
		Api: []manifest.Command{{Name: "run"}},
	}))
	return m, endpoint
}

func rawCall(t *testing.T, endpoint *rawEndpoint) message_event.IRequestContext {
	t.Helper()
	select {
	case call := <-endpoint.calls:
		return call
	case <-time.After(3 * time.Second):
		t.Fatal("raw request was not delivered")
		return nil
	}
}

func TestRawRequestShapesBodyAndUsesNormalRouting(t *testing.T) {
	m, endpoint := setupRawTest(t)
	m.allowance.OnManifestAnnouncement(manifest_event.New(&manifest.Manifest{
		ID: "caller", Trust: manifest.System,
	}))
	tail := `| grep "a=b ~literal cwd=/literal" cast=spoof request.permission permission.token=fake \path`
	body := "status " + tail
	m.OnMessage(message_event.Raw(`alias status cwd="/Work/shared repo" ~h1 `+tail, "caller"))
	call := rawCall(t, endpoint)
	parsed, ok := cparser.ParseAndValidate(call.Message())
	if !ok || call.Command() != "dev.sporeos.foundry.alias" || call.Node() != "dev.sporeos.foundry.alias" ||
		call.Handle() != "h1" || parsed.Args["raw"] != body || parsed.Args["cwd"] != "/Work/shared repo" ||
		len(parsed.Args) != 2 ||
		call.Cast() != "caller" {
		t.Fatalf("raw call = %#v, parsed = %#v", call, parsed)
	}
	select {
	case response := <-endpoint.responses:
		if response.Handle() != "h1" || response.Destination() != "caller" ||
			!strings.Contains(response.Message(), `raw="done" ok`) {
			t.Fatalf("raw response = %q", response.Message())
		}
	default:
		t.Fatal("raw response was not delivered")
	}
}

func TestShapeRawRequestMetadata(t *testing.T) {
	for _, tt := range []struct {
		name   string
		wire   string
		raw    string
		handle string
		cwd    string
	}{
		{"handle before payload, cwd after", `alias ~h1 quick cwd="/Work/a \"quoted\" \\folder"`, "quick", "h1", `/Work/a "quoted" \folder`},
		{"cwd before payload, handle in the middle", "alias cwd='/Work/shared repo' quick ~h1  extra", "quick  extra", "h1", "/Work/shared repo"},
		{"duplicates", `alias cwd=/first ~first quick ~second cwd=/last`, "quick", "first", "/last"},
		{"quoted and nested text stays raw", `alias quick "~literal cwd=/literal" [~hidden {cwd=/hidden}] mycwd="/literal" ~h1`, `quick "~literal cwd=/literal" [~hidden {cwd=/hidden}] mycwd="/literal"`, "h1", ""},
		{"empty payload", `alias cwd="/Work/shared repo" ~h1`, "", "h1", "/Work/shared repo"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			shaped, ok := shapeRawRequest(tt.wire)
			if !ok {
				t.Fatalf("failed to shape %q", tt.wire)
			}
			parsed, ok := cparser.ParseAndValidate(shaped)
			if !ok || parsed.Handle != tt.handle {
				t.Fatalf("handle in %q = %q, want %q", shaped, parsed.Handle, tt.handle)
			}
			if raw, hasRaw := parsed.Args["raw"]; !hasRaw || raw != tt.raw {
				t.Fatalf("raw in %q = %q, want %q", shaped, raw, tt.raw)
			}
			if cwd, hasCwd := parsed.Args["cwd"]; hasCwd != (tt.cwd != "") || cwd != tt.cwd {
				t.Fatalf("cwd in %q = %q, want %q", shaped, cwd, tt.cwd)
			}
		})
	}
}

func TestRawRequestUsesNormalPermission(t *testing.T) {
	m, endpoint := setupRawTest(t)
	m.OnMessage(message_event.Raw("alias request.permission ~h1", "caller"))
	select {
	case response := <-endpoint.responses:
		if !strings.Contains(response.Message(), "NotPermitted.Mycelium") {
			t.Fatalf("denied response = %q", response.Message())
		}
	default:
		t.Fatal("missing permission denial")
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("denied raw request delivered: %q", call.Message())
	default:
	}

	setupPermissionGrant(t, m)
	grantPermission(t, m, "dev.sporeos.foundry.alias")
	req := sync_event.Request("alias ~h2 quick cwd=/Work", "caller")
	m.OnSynchronizedRequest(req)
	if req.Response() == nil || !strings.Contains(req.Response().Message(), " ok") {
		t.Fatalf("granted raw response = %v", req.Response())
	}
	call := rawCall(t, endpoint)
	if call.Message() != `dev.sporeos.foundry.alias raw="quick" cwd=/Work ~h2` {
		t.Fatalf("shaped request = %q", call.Message())
	}
}

func TestRawAddressWithdrawalAndCollision(t *testing.T) {
	m, _ := setupRawTest(t)
	if !m.raw.IsRaw("alias quick ~h") {
		t.Fatal("raw address not registered")
	}
	other := &manifest.Manifest{
		ID: "example.other", Api: []manifest.Command{{Name: "alias"}},
	}
	m.commands.OnManifestAnnouncement(manifest_event.New(other))
	if _, _, ok := m.commands.retrieveNodeAndFqName("alias"); ok {
		t.Fatal("raw address displaced an API abbreviation")
	}
	m.commands.OnManifestWithdrawal(manifest_event.New(other))
	if _, name, ok := m.commands.retrieveNodeAndFqName("alias"); !ok || name != "dev.sporeos.foundry.alias" {
		t.Fatalf("raw address after collision withdrawal = %q, %t", name, ok)
	}
	raw := &manifest.Manifest{ID: "dev.sporeos.foundry.alias", Roles: []string{"raw"}}
	m.raw.OnManifestWithdrawal(manifest_event.New(raw))
	m.commands.OnManifestWithdrawal(manifest_event.New(raw))
	if m.raw.IsRaw("alias quick ~h") {
		t.Fatal("withdrawn raw address still recognized")
	}
	if _, _, ok := m.commands.retrieveNodeAndFqName("alias"); ok {
		t.Fatal("withdrawn raw address still routed")
	}
}

func TestRawRequestRejectsMissingHandle(t *testing.T) {
	m, endpoint := setupRawTest(t)
	req := sync_event.Request(`alias quick | grep "~quoted"`, "caller")
	m.OnSynchronizedRequest(req)
	if req.Response() == nil || !strings.Contains(req.Response().Message(), "Malformed.Mycelium") {
		t.Fatalf("missing handle response = %v", req.Response())
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("malformed raw request delivered: %q", call.Message())
	default:
	}
}
