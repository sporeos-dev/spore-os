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
	"spored/internal/utilities/out"
	"testing"
	"time"
)

func TestDynamicHintForwardsTextAndFormat(t *testing.T) {
	event.Init()
	m := New()
	m.Open()
	defer m.Close()
	man := &manifest.Manifest{
		ID: "example.guide", Roles: []string{"hint"},
		Api: []manifest.Command{{Name: "start"}},
	}
	hintHandler := role_node.Hint()
	hintHandler.Open(man)
	defer hintHandler.Close()
	provider := request_node.New()
	provider.Open(man)
	defer provider.Close()
	probe := &dynamicHintProbe{
		Base: base.New(), requests: make(chan string, 1), replies: make(chan message_event.IResponseContext, 1),
	}
	provider.Connect(probe)
	event.Subscribe(probe)
	defer event.Unsubscribe(probe)
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))

	for _, tt := range []struct {
		name       string
		fields     string
		wantText   string
		hasText    bool
		wantFormat string
		hasFormat  bool
	}{
		{
			name:     "multiline plain text and suggestions",
			fields:   out.Pair("hint", "Aliases:\n- build \"project\" at C:\\work").String() + ` suggestions=["custom"]`,
			wantText: "Aliases:\n- build \"project\" at C:\\work",
			hasText:  true,
		},
		{
			name:       "json as opaque string",
			fields:     out.Pair("hint", `{"items":["a","b"]}`).String() + ` hint_format=json`,
			wantText:   `{"items":["a","b"]}`,
			hasText:    true,
			wantFormat: "json",
			hasFormat:  true,
		},
		{
			name:       "yaml as opaque string",
			fields:     out.Pair("hint", "items:\n  - value\n").String() + ` hint_format=yaml`,
			wantText:   "items:\n  - value\n",
			hasText:    true,
			wantFormat: "yaml",
			hasFormat:  true,
		},
		{
			name:       "empty text",
			fields:     `hint="" hint_format=text`,
			hasText:    true,
			wantFormat: "text",
			hasFormat:  true,
		},
		{
			name:   "orphan format",
			fields: `hint_format=json suggestions=["custom"]`,
		},
		{
			name:     "invalid suggestions retain hint",
			fields:   `hint="useful" suggestions=[null]`,
			wantText: "useful",
			hasText:  true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m.OnMessage(message_event.Raw(`? example.guide sta ~caller`, man.ID))
			var request string
			select {
			case request = <-probe.requests:
			case <-time.After(3 * time.Second):
				t.Fatal("no provider request")
			}
			parsedRequest, ok := cparser.ParseAndValidate(request)
			if !ok {
				t.Fatalf("invalid provider request: %q", request)
			}
			m.OnMessage(message_event.Raw("~"+parsedRequest.Handle+":example.guide.hint "+tt.fields+" ok", man.ID))

			var reply message_event.IResponseContext
			select {
			case reply = <-probe.replies:
			case <-time.After(3 * time.Second):
				t.Fatal("no hint response")
			}
			parsed, ok := cparser.ParseAndValidate(reply.Message())
			if !ok {
				t.Fatalf("invalid hint response: %q", reply.Message())
			}
			if got, exists := parsed.Args["hint"]; exists != tt.hasText || got != tt.wantText {
				t.Errorf("hint = %q, present %t; want %q, present %t", got, exists, tt.wantText, tt.hasText)
			}
			if got, exists := parsed.Args["hint_format"]; exists != tt.hasFormat || got != tt.wantFormat {
				t.Errorf("hint_format = %q, present %t; want %q, present %t", got, exists, tt.wantFormat, tt.hasFormat)
			}
			if _, exists := parsed.Args["suggestions"]; exists {
				t.Errorf("unexpected suggestions in hint response: %q", reply.Message())
			}
		})
	}
}
