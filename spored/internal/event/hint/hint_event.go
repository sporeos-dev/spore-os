package hint_event

import (
	"slices"
	"spored/internal/utilities/out"
)

const ProviderActor = "SPORE.hub"

type IHintContext interface {
	Body() string
	LastStage() string
	Cwd() string
	Origin() string
	NodeID() string
	AppendHint(hint out.IOut)
	AppendSuggestion(name string)
}

type IHintHandler interface {
	OnHint(ctx IHintContext)
}

// ----- implementation

type hintContext struct {
	body        string
	lastStage   string
	cwd         string
	origin      string
	nodeID      string
	hints       []out.IOut
	suggestions []string
}

func Hint(body, lastStage, cwd, origin, nodeID string) *hintContext {
	return &hintContext{
		body:      body,
		lastStage: lastStage,
		cwd:       cwd,
		origin:    origin,
		nodeID:    nodeID,
	}
}

func (h *hintContext) Body() string      { return h.body }
func (h *hintContext) LastStage() string { return h.lastStage }
func (h *hintContext) Cwd() string       { return h.cwd }
func (h *hintContext) Origin() string    { return h.origin }
func (h *hintContext) NodeID() string    { return h.nodeID }

func (h *hintContext) AppendHint(hint out.IOut) {
	h.hints = append(h.hints, hint)
}

func (h *hintContext) Hints() []out.IOut {
	return slices.Clone(h.hints)
}

func (h *hintContext) AppendSuggestion(name string) {
	h.suggestions = append(h.suggestions, name)
}

func (h *hintContext) Suggestions() []string {
	names := slices.Clone(h.suggestions)
	slices.Sort(names)
	return slices.Compact(names)
}
