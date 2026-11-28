// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package mycelium

import (
	"slices"
	"spored/internal/base"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	"strings"
	"testing"
)

func TestExtractStreamFields(t *testing.T) {
	event.Init()
	tests := []struct {
		name   string
		raw    string
		fields []string
		ok     bool
	}{
		{"one field", "~h:node.run output=<<", []string{"output"}, true},
		{"multiple fields", "~h:node.run output1=<< output2=<<", []string{"output1", "output2"}, true},
		{"ordinary values", `~h:node.run flag text="output=<<" data=[{value: "inner=<<"}] output=<<`, []string{"output"}, true},
		{"no fields", "~h:node.run ok output=hello", nil, true},
		{"empty input", "", nil, true},
		{"malformed input", `~h:node.run output=<< other="unclosed`, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields, ok := extractStreamFields(tt.raw)
			if ok != tt.ok || !slices.Equal(fields, tt.fields) {
				t.Fatalf("extractStreamFields(%q) = %v, %t; want %v, %t",
					tt.raw, fields, ok, tt.fields, tt.ok)
			}
		})
	}
}

func TestExtractStreamInfo(t *testing.T) {
	event.Init()
	tests := []struct {
		name   string
		raw    string
		state  streamState
		nameID string
		ok     bool
	}{
		{"ordinary response", "~h:node.run ok output=hello", streamNone, "", true},
		{"quoted marker", `~h:node.run ok output="literal << and >>"`, streamNone, "", true},
		{"quoted declaration", `~h:node.run ok text="output=<<"`, streamNone, "", true},
		{"unclosed quoted literal", `~h:node.run text="output=<<`, streamNone, "", true},
		{"unclosed nested literal", `~h:node.run data=[{value: "output=<<"`, streamNone, "", true},
		{"escaped quote in malformed literal", `~h:node.run text="escaped \" output=<<`, streamNone, "", true},
		{"marker inside unquoted value", `~h:node.run text=output=<< other="unclosed`, streamNone, "", true},
		{"structured value", `~h:node.run ok data=[{value: "output=<<"}]`, streamNone, "", true},
		{"open", "~h:node.run output=<<", streamOpen, "node.run", true},
		{"multiple fields", `~h:node.run flag text="literal <<" output=<< other=<<`, streamOpen, "node.run", true},
		{"chunk", "~h:output<< hello", streamChunk, "output", true},
		{"empty chunk", "~h:output<< ", streamChunk, "output", true},
		{"literal markers in payload", `~h:output<< << and >> \n`, streamChunk, "output", true},
		{"close", "~h:output>>", streamClose, "output", true},
		{"open missing handle", "~:node.run output=<<", streamOpen, "", false},
		{"open missing capability", "~h: output=<<", streamOpen, "", false},
		{"open missing tilde", "h:node.run output=<<", streamOpen, "", false},
		{"empty declaration", "~h:node.run =<<", streamOpen, "", false},
		{"malformed declaration", "~h:node.run output=<<suffix", streamOpen, "", false},
		{"duplicate stream field", "~h:node.run output=<< output=<<", streamOpen, "", false},
		{"duplicate ordinary field", "~h:node.run output=other output=<<", streamOpen, "", false},
		{"open with status", "~h:node.run ok output=<<", streamOpen, "", false},
		{"open with malformed later field", `~h:node.run output=<< other="unclosed`, streamOpen, "", false},
		{"open after malformed field", `~h:node.run other=] output=<<`, streamOpen, "", false},
		{"open after quoted marker", `~h:node.run text="output=<<" output=<< other="unclosed`, streamOpen, "", false},
		{"malformed declaration with quote", `~h:node.run output=<<"unclosed`, streamOpen, "", false},
		{"malformed declaration with bracket", `~h:node.run output=<<]`, streamOpen, "", false},
		{"missing chunk handle", "~:output<< text", streamChunk, "", false},
		{"missing chunk field", "~h:<< text", streamChunk, "", false},
		{"missing chunk separator", "~h:output<<text", streamChunk, "", false},
		{"tab instead of chunk separator", "~h:output<<\ttext", streamChunk, "", false},
		{"newline in payload", "~h:output<< first\nsecond", streamChunk, "", false},
		{"missing close field", "~h:>>", streamClose, "", false},
		{"trailing close content", "~h:output>> extra", streamClose, "", false},
		{"invalid field", "~h:out:put>>", streamClose, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state, name, ok := extractStreamInfo(tt.raw)
			if state != tt.state || name != tt.nameID || ok != tt.ok {
				t.Fatalf("extractStreamInfo(%q) = %v, %q, %t; want %v, %q, %t",
					tt.raw, state, name, ok, tt.state, tt.nameID, tt.ok)
			}
		})
	}
}

func TestExtractStreamInfoWitnessesMalformedStream(t *testing.T) {
	event.Init()
	subscriber := &extractionWitnessSubscriber{Base: base.New()}
	event.Subscribe(subscriber)
	defer event.Unsubscribe(subscriber)

	for _, tt := range []struct {
		raw   string
		state streamState
	}{
		{"~h:output<<missing-separator", streamChunk},
		{`~h:node.run output=<< other="unclosed`, streamOpen},
	} {
		subscriber.events = nil
		state, name, ok := extractStreamInfo(tt.raw)
		if state != tt.state || name != "" || ok {
			t.Fatalf("extractStreamInfo(%q) = %v, %q, %t", tt.raw, state, name, ok)
		}
		if len(subscriber.events) != 1 || !strings.Contains(subscriber.events[0].Message(), "Malformed.Mycelium") {
			t.Fatalf("witness events = %v", subscriber.events)
		}
	}

}

func TestMalformedStreamOpeningDoesNotConsumeHandle(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
	m.OnMessage(message_event.Raw("source.read ~h", "caller"))
	pipeCall(t, endpoint)

	m.OnMessage(message_event.Raw("~h:source.read output=<<suffix", "source"))
	m.OnMessage(message_event.Raw("~h:source.read ok", "source"))

	response := pipeResult(t, endpoint)
	if !strings.HasPrefix(response.Message(), "~h:source.read ok") {
		t.Fatalf("response = %q", response.Message())
	}
}
