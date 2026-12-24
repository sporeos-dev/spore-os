package role_node

import (
	"slices"
	"spored/internal/base"
	"spored/internal/event"
	hint_event "spored/internal/event/hint"
	"spored/internal/manifest"
	"spored/internal/utilities/message"
	"spored/internal/utilities/out"
	"strings"
	"sync"
)

var _ hint_event.IHintHandler = (*HintHandler)(nil)

type HintHandler struct {
	*base.Base
	man    *manifest.Manifest
	mu     sync.RWMutex
	writer iwriter
}

func Hint() *HintHandler {
	return &HintHandler{
		Base: base.New().SetName("hint-handler"),
	}
}

func (h *HintHandler) Open(man *manifest.Manifest) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.SetId(man.ID)
	h.man = man
	event.Subscribe(h)
}

func (h *HintHandler) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()

	event.Unsubscribe(h)
	h.man = nil
}

func (h *HintHandler) Connect(writer iwriter) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.writer = writer
}

func (h *HintHandler) Disconnect() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.writer = nil
}

func (h *HintHandler) OnHint(ctx hint_event.IHintContext) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if h.man == nil {
		return
	}

	fields := strings.Fields(ctx.LastStage())
	if len(fields) == 0 {
		return
	}

	n := ctx.NodeID()
	if n == "" {
		h.suggestSubjects(ctx, fields[0])
	} else if n == h.man.ID {
		h.describeSubject(ctx, fields)
	}
}

func (h *HintHandler) suggestSubjects(ctx hint_event.IHintContext, prefix string) {
	if matchesSubjectPrefix(h.man.ID, prefix) {
		ctx.AppendSuggestion(h.man.ID)
	}
	for _, cmd := range h.man.Api {
		subject := h.man.ID + "." + cmd.Name
		if matchesSubjectPrefix(subject, prefix) {
			ctx.AppendSuggestion(subject)
		}
	}
}

func (h *HintHandler) describeSubject(ctx hint_event.IHintContext, fields []string) {
	token := fields[0]
	subjectFields := 1
	nodeSelected := token == h.man.ID || (slices.Contains(h.man.Roles, "raw") && matchesSubject(h.man.ID, token))
	if nodeSelected {
		token = ""
		if len(fields) == 1 {
			ctx.AppendHint(out.Pair("node", h.man.ID))
			ctx.AppendHint(out.Pair("name", h.man.Name))
			ctx.AppendHint(out.Pair("description", h.man.Description))
		} else {
			token = fields[1]
			subjectFields++
		}
	}

	for _, cmd := range h.man.Api {
		subject := h.man.ID + "." + cmd.Name
		if (nodeSelected && cmd.Name == token) || (!nodeSelected && matchesSubject(subject, token)) {
			ctx.AppendHint(out.Pair("capability", subject))
			ctx.AppendHint(out.Pair("description", cmd.Description))
			if len(cmd.Usage) > 0 {
				ctx.AppendHint(out.Array("usage", cmd.Usage))
			}
			appendInputHints(ctx, cmd.Inputs, len(fields) > subjectFields)
			return
		}
	}

	var matched bool
	for _, cmd := range h.man.Api {
		subject := h.man.ID + "." + cmd.Name
		if matchesSubjectPrefix(subject, token) {
			ctx.AppendSuggestion(subject)
			matched = true
		}
	}
	if !matched {
		for _, cmd := range h.man.Api {
			ctx.AppendSuggestion(h.man.ID + "." + cmd.Name)
		}
	}
}

func appendInputHints(ctx hint_event.IHintContext, inputs *[]manifest.Input, hasInput bool) {
	if inputs == nil {
		return
	}
	prefix, suggest := "", true
	if hasInput {
		prefix, suggest = message.LastBareField(ctx.LastStage())
	}

	var required []string
	for _, input := range *inputs {
		name := input.Name
		if input.Type != "flag" {
			name += "="
		}
		if input.Required {
			required = append(required, name)
		}
		if suggest && strings.HasPrefix(name, prefix) {
			ctx.AppendSuggestion(name)
		}
	}
	if len(required) > 0 {
		ctx.AppendHint(out.Array("required", required))
	}
}

func matchesSubject(subject, token string) bool {
	return subject == token || strings.HasSuffix(subject, "."+token)
}

func matchesSubjectPrefix(subject, prefix string) bool {
	for {
		if strings.HasPrefix(subject, prefix) {
			return true
		}
		_, rest, ok := strings.Cut(subject, ".")
		if !ok {
			return false
		}
		subject = rest
	}
}
