// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package mycelium

import (
	"fmt"
	"slices"
	"spored/internal/cparser"
	message_event "spored/internal/event/message"
	"strings"
	"testing"
)

func TestStreamResponseAssemblesPayload(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
	m.OnMessage(message_event.Raw("source.read ~h", "caller"))
	pipeCall(t, endpoint)

	for _, raw := range []string{
		`~h:source.read note="output=<<" output=<< empty=<< spaces=<<`,
		`~h:output<<  first\n`,
		`~h:output<< capture=foo | "literal \q \\ \t`,
		"~h:output<< ",
		"~h:empty<< ",
		"~h:spaces<<   ",
		"~h:output>>",
		"~h:empty>>",
		"~h:spaces>>",
		"~h:source.read ok",
	} {
		m.OnMessage(message_event.Raw(raw, "source"))
	}

	response := pipeResult(t, endpoint)
	if strings.ContainsAny(response.Message(), "\r\n") {
		t.Fatalf("response contains a physical line break: %q", response.Message())
	}
	parsed, ok := cparser.ParseAndValidate(response.Message())
	if !ok {
		t.Fatalf("invalid response: %q", response.Message())
	}
	if got, want := parsed.Args["output"], " first\ncapture=foo | \"literal \\q \\ \t"; got != want {
		t.Errorf("output = %q; want %q", got, want)
	}
	if parsed.Args["empty"] != "" || parsed.Args["spaces"] != "  " || parsed.Args["note"] != "output=<<" {
		t.Errorf("response fields = %#v", parsed.Args)
	}
	if !slices.Contains(parsed.Flags, "ok") {
		t.Errorf("response flags = %v", parsed.Flags)
	}
}

func TestStreamErrorOmitsUnfinishedFields(t *testing.T) {
	for _, origin := range []string{"source", "dev.sporeos.SPORE"} {
		t.Run(origin, func(t *testing.T) {
			m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
			m.OnMessage(message_event.Raw("source.read ~h", "caller"))
			pipeCall(t, endpoint)

			for _, raw := range []string{
				`~h:source.read note="pending=<<" output=<< pending=<<`,
				"~h:output<< done",
				"~h:output>>",
				"~h:pending<< incomplete",
			} {
				m.OnMessage(message_event.Raw(raw, "source"))
			}
			m.OnMessage(message_event.Raw(
				`~h:source.read error code=Generic.Node what="operation failed"`, origin))

			response := pipeResult(t, endpoint)
			parsed, ok := cparser.ParseAndValidate(response.Message())
			if !ok || !slices.Contains(parsed.Flags, "error") || parsed.Args["output"] != "done" ||
				parsed.Args["note"] != "pending=<<" || parsed.Args["what"] != "operation failed" {
				t.Fatalf("response = %q; parsed = %#v", response.Message(), parsed)
			}
			if _, exists := parsed.Args["pending"]; exists {
				t.Fatalf("unfinished field in response: %q", response.Message())
			}
			if response.Origin() != origin {
				t.Fatalf("origin = %q; want %q", response.Origin(), origin)
			}
		})
	}
}

func TestInvalidStreamCompletionFailsRequest(t *testing.T) {
	tests := []struct {
		name  string
		final string
		close bool
	}{
		{"wrong capability", "~h:wrong ok", true},
		{"missing status", "~h:source.read other", true},
		{"conflicting statuses", "~h:source.read ok error code=Generic.Node what=failed", true},
		{"duplicate status", "~h:source.read ok ok", true},
		{"malformed response", `~h:source.read ok what="unclosed`, true},
		{"reserved capture", "~h:source.read ok capture=source", true},
		{"repeated field", "~h:source.read ok output=other", true},
		{"repeated ordinary field", "~h:source.read ok note=other", true},
		{"repeated flag", "~h:source.read ok extra", true},
		{"success with open field", "~h:source.read ok", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
			m.OnMessage(message_event.Raw("source.read ~h", "caller"))
			pipeCall(t, endpoint)
			m.OnMessage(message_event.Raw("~h:source.read note=original extra output=<<", "source"))
			if tt.close {
				m.OnMessage(message_event.Raw("~h:output>>", "source"))
			}
			m.OnMessage(message_event.Raw(tt.final, "source"))

			response := pipeResult(t, endpoint)
			parsed, ok := cparser.ParseAndValidate(response.Message())
			if !ok || parsed.Command != "source.read" || !slices.Contains(parsed.Flags, "error") ||
				parsed.Args["code"] != "Malformed.Mycelium" || response.Origin() != "dev.sporeos.SPORE" {
				t.Fatalf("response = %q from %q; parsed = %#v", response.Message(), response.Origin(), parsed)
			}
			if m.handles.checkHandle("h", "source") {
				t.Fatal("request handle was not consumed")
			}
			m.streams.mu.RLock()
			_, exists := m.streams.streams["h"]
			m.streams.mu.RUnlock()
			if exists {
				t.Fatal("failed stream was not removed")
			}
		})
	}
}

func TestUnexpectedNodeCannotModifyStream(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
	m.OnMessage(message_event.Raw("source.read ~h", "caller"))
	pipeCall(t, endpoint)
	m.OnMessage(message_event.Raw("~h:source.read output=<<", "source"))
	m.OnMessage(message_event.Raw("~h:output<< injected", "intruder"))
	m.OnMessage(message_event.Raw("~h:output<<missing-separator", "intruder"))
	m.OnMessage(message_event.Raw("~h:source.read ok", "intruder"))
	m.OnMessage(message_event.Raw("~h:output<< actual", "source"))
	m.OnMessage(message_event.Raw("~h:output>>", "source"))
	m.OnMessage(message_event.Raw("~h:source.read ok", "source"))

	response := pipeResult(t, endpoint)
	parsed, ok := cparser.ParseAndValidate(response.Message())
	if !ok || parsed.Args["output"] != "actual" || response.Origin() != "source" {
		t.Fatalf("response = %q from %q", response.Message(), response.Origin())
	}
}

func TestBadStreamFrameFailsSuccessfulCompletion(t *testing.T) {
	tests := []struct {
		name   string
		frames []string
	}{
		{"malformed chunk", []string{"~h:output<<missing-separator", "~h:output>>"}},
		{"unknown chunk field", []string{"~h:unknown<< data", "~h:output>>"}},
		{"chunk after close", []string{"~h:output>>", "~h:output<< data"}},
		{"unknown close field", []string{"~h:unknown>>", "~h:output>>"}},
		{"duplicate close", []string{"~h:output>>", "~h:output>>"}},
		{"malformed close", []string{"~h:output>> extra", "~h:output>>"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
			m.OnMessage(message_event.Raw("source.read ~h", "caller"))
			pipeCall(t, endpoint)
			m.OnMessage(message_event.Raw("~h:source.read output=<<", "source"))
			for _, frame := range tt.frames {
				m.OnMessage(message_event.Raw(frame, "source"))
			}
			m.OnMessage(message_event.Raw("~h:source.read ok", "source"))

			response := pipeResult(t, endpoint)
			parsed, ok := cparser.ParseAndValidate(response.Message())
			if !ok || !slices.Contains(parsed.Flags, "error") ||
				parsed.Args["code"] != "Malformed.Mycelium" ||
				parsed.Args["what"] != "invalid stream frame" ||
				response.Origin() != "dev.sporeos.SPORE" {
				t.Fatalf("response = %q from %q; parsed = %#v", response.Message(), response.Origin(), parsed)
			}
		})
	}
}

func TestBadStreamFramePreservesNodeErrorWithoutStreamedFields(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
	m.OnMessage(message_event.Raw("source.read ~h", "caller"))
	pipeCall(t, endpoint)
	for _, frame := range []string{
		"~h:source.read note=keep output=<< other=<< pending=<<",
		"~h:output<<missing-separator",
		"~h:output>>",
		"~h:other<< valid",
		"~h:other>>",
		`~h:source.read error code=Generic.Node what="operation failed"`,
	} {
		m.OnMessage(message_event.Raw(frame, "source"))
	}

	response := pipeResult(t, endpoint)
	parsed, ok := cparser.ParseAndValidate(response.Message())
	if !ok || !slices.Contains(parsed.Flags, "error") || parsed.Args["code"] != "Generic.Node" ||
		parsed.Args["what"] != "operation failed" || parsed.Args["note"] != "keep" ||
		response.Origin() != "source" {
		t.Fatalf("response = %q from %q; parsed = %#v", response.Message(), response.Origin(), parsed)
	}
	for _, field := range []string{"output", "other", "pending"} {
		if _, exists := parsed.Args[field]; exists {
			t.Errorf("stream field %q included in response: %q", field, response.Message())
		}
	}
}

func TestPipeWaitsForStreamCompletion(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		name := "success"
		if invalid {
			name = "invalid completion"
		}
		t.Run(name, func(t *testing.T) {
			m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
			m.OnMessage(message_event.Raw("source.read ~h | target.write", "caller"))
			first := pipeCall(t, endpoint)

			for _, frame := range []string{
				fmt.Sprintf("~%s:source.read data=<<", first.Handle()),
				fmt.Sprintf(`~%s:data<< first\nsecond`, first.Handle()),
				fmt.Sprintf("~%s:data>>", first.Handle()),
			} {
				m.OnMessage(message_event.Raw(frame, "source"))
			}
			select {
			case call := <-endpoint.calls:
				t.Fatalf("pipe advanced before completion: %s", call.Command())
			case response := <-endpoint.responses:
				t.Fatalf("pipe responded before completion: %q", response.Message())
			default:
			}

			command := "source.read"
			if invalid {
				command = "wrong"
			}
			m.OnMessage(message_event.Raw(fmt.Sprintf("~%s:%s ok", first.Handle(), command), "source"))

			if invalid {
				response := pipeResult(t, endpoint)
				parsed, ok := cparser.ParseAndValidate(response.Message())
				if !ok || parsed.Handle != "h" || parsed.Command != "source.read" ||
					parsed.Args["code"] != "Malformed.Mycelium" || response.Origin() != "dev.sporeos.SPORE" {
					t.Fatalf("response = %q from %q; parsed = %#v", response.Message(), response.Origin(), parsed)
				}
				select {
				case call := <-endpoint.calls:
					t.Fatalf("pipe advanced after invalid completion: %s", call.Command())
				default:
				}
				return
			}

			second := pipeCall(t, endpoint)
			parsed, ok := cparser.ParseAndValidate(second.Message())
			if !ok || parsed.Args["data"] != "first\nsecond" {
				t.Fatalf("forwarded request = %q; parsed = %#v", second.Message(), parsed)
			}
			m.OnMessage(message_event.Raw(fmt.Sprintf("~%s:target.write ok", second.Handle()), "target"))
			if response := pipeResult(t, endpoint); !strings.HasPrefix(response.Message(), "~h:target.write ") {
				t.Fatalf("response = %q", response.Message())
			}
		})
	}
}
