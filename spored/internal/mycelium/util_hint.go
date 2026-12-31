package mycelium

import (
	"crypto/rand"
	"encoding/json"
	"slices"
	"spored/internal/cparser"
	"spored/internal/event"
	hint_event "spored/internal/event/hint"
	message_event "spored/internal/event/message"
	"spored/internal/utilities/error"
	"spored/internal/utilities/out"
	"spored/internal/utilities/parse"
	"spored/internal/witness"
	"strings"
	"time"
)

const hintProviderTimeout = 500 * time.Millisecond

type hintRequest struct {
	body      string
	lastStage string
	handle    string
	cwdField  string
}

type providerHint struct {
	text        string
	format      string
	hasText     bool
	hasFormat   bool
	suggestions []string
}

func (m *Mycelium) handleHint(raw, origin string) message_event.IResponseContext {
	witness.Incoming(raw, origin)
	hint, ok := shapeHintRequest(raw)
	if !ok {
		return nil
	}

	_, requester, actor := deconstructOrigin(origin)
	if !m.handles.mapHandle(hint.handle, origin, "") {
		return message_event.ResponseError(error.HandleInUse, error.Mycelium, "handle in use", hint.handle, "hint", actor)
	}
	waitingForProvider := false
	defer func() {
		if !waitingForProvider {
			m.handles.deleteHandle(hint.handle)
		}
	}()

	reply := "~" + hint.handle + ":hint"
	if hint.body == "" {
		reply += " " + out.Array("nodes", m.hints.nodeIDs()).String() + " ok"
		return message_event.Response(reply, "dev.sporeos.SPORE", hint.handle, actor)
	}

	if hint.lastStage != hint.body {
		witness.Spore("shortened to: ? " + hint.lastStage)
	}

	cwd := parse.UnquoteValue(strings.TrimPrefix(hint.cwdField, "cwd="))
	nodeID := m.getRelevantNodeID(hint.lastStage)
	hintCtx := hint_event.Hint(hint.body, hint.lastStage, cwd, origin, nodeID)
	event.Dispatch().Hint.Notify(hintCtx)

	finish := func() message_event.IResponseContext {
		hints := hintCtx.Hints()
		// Suggestions are disabled for now.
		// if names := hintCtx.Suggestions(); len(names) > 0 {
		// 	hints = append(hints, out.Array("suggestions", names))
		// }
		if fields := out.Join(hints...); fields != "" {
			reply += " " + fields
		}
		return message_event.Response(reply+" ok", "dev.sporeos.SPORE", hint.handle, actor)
	}

	if nodeID == "" || !m.hints.isProvider(nodeID) {
		return finish()
	}

	waitingForProvider = true
	go func() {
		provider := m.providerHint(hint, nodeID, requester)
		if provider.hasText {
			hintCtx.AppendHint(out.Pair("hint", provider.text))
			if provider.hasFormat {
				hintCtx.AppendHint(out.Pair("hint_format", provider.format))
			}
		}
		for _, suggestion := range provider.suggestions {
			hintCtx.AppendSuggestion(suggestion)
		}
		response := finish()
		m.handles.deleteHandle(hint.handle)
		event.Dispatch().Response.Notify(response)
	}()
	return nil
}

func (m *Mycelium) providerHint(hint hintRequest, nodeID, requester string) providerHint {
	// This implicit endpoint is callable only from the hub's resolved hint path.
	subject := nodeID + ".hint"
	handle := "spore_hint_" + rand.Text()
	cast := hint_event.ProviderActor + ":" + requester
	if !m.handles.mapHandle(handle, cast, nodeID) {
		return providerHint{}
	}
	raw := subject + " " + out.Pair("body", hint.body).String()
	if hint.cwdField != "" {
		raw += " " + hint.cwdField
	}
	raw += " ~" + handle
	timeout := hintProviderTimeout
	request := message_event.Request(raw, cast, subject, nodeID, handle)
	response := m.awaitRequest(request, &timeout, error.Mycelium, subject, hint_event.ProviderActor, true)
	parsed, ok := cparser.ParseAndValidate(response.Message())
	if !ok {
		return providerHint{}
	}
	if parsed.Type != cparser.TypeResponse || parsed.Handle != handle || parsed.Command != subject {
		witness.Error(error.Malformed, error.Mycelium, "unexpected hint provider response", out.Pair("node", nodeID))
		return providerHint{}
	}
	if slices.Contains(parsed.Flags, "error") || slices.Contains(parsed.Flags, "cancelled") {
		witness.Spore("hint provider did not complete", out.Pair("node", nodeID), out.Pair("code", parsed.Args["code"]))
		return providerHint{}
	}
	if response.Origin() != nodeID {
		witness.Error(error.Malformed, error.Mycelium, "unexpected hint provider origin", out.Pair("node", nodeID))
		return providerHint{}
	}
	result := providerHint{}
	result.text, result.hasText = parsed.Args["hint"]
	result.format, result.hasFormat = parsed.Args["hint_format"]
	if result.hasFormat && !result.hasText {
		witness.Error(error.Malformed, error.Mycelium, "hint provider format requires hint text", out.Pair("node", nodeID))
		result.hasFormat = false
	}

	wire, ok := parsed.Args["suggestions"]
	if !ok {
		return result
	}
	var values []*string
	if err := json.Unmarshal([]byte(wire), &values); err != nil || values == nil {
		witness.Error(error.Malformed, error.Mycelium, "hint provider suggestions must be an array of strings", out.Pair("node", nodeID))
		return result
	}
	names := make([]string, 0, len(values))
	for _, value := range values {
		if value == nil || strings.ContainsRune(*value, 0) {
			witness.Error(error.Malformed, error.Mycelium, "invalid hint provider suggestion", out.Pair("node", nodeID))
			return result
		}
		names = append(names, *value)
	}
	result.suggestions = names
	return result
}

func shapeHintRequest(raw string) (hintRequest, bool) {
	payload, ok := strings.CutPrefix(raw, "?")
	if !ok {
		witness.Error(error.Malformed, error.Mycelium, "missing hint request prefix")
		return hintRequest{}, false
	}

	body, handle, cwdField, ok := splitRequestText(payload, "hint")
	if !ok {
		return hintRequest{}, false
	}
	if strings.ContainsAny(handle, "<>") {
		witness.Error(error.Malformed, error.Mycelium, "bad hint request handle")
		return hintRequest{}, false
	}

	stages := splitPipe(body)
	return hintRequest{
		body:      body,
		lastStage: stages[len(stages)-1],
		handle:    handle,
		cwdField:  cwdField,
	}, true
}

func (m *Mycelium) getRelevantNodeID(lastStage string) string {
	for start, end := range topLevelTokens(lastStage) {
		return m.hints.resolveNodeID(lastStage[start:end])
	}
	return ""
}
