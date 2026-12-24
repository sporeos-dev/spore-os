package role_node

import (
	"slices"
	"spored/internal/base"
	"spored/internal/event"
	role_event "spored/internal/event/role"
	"spored/internal/manifest"
	"sync"
)

var _ role_event.IStreamHandler = (*StreamHandler)(nil)

type iwriter interface {
	WriteRaw(s string)
}

type StreamHandler struct {
	*base.Base
	mu     sync.RWMutex
	writer iwriter
}

func New() *StreamHandler {
	return &StreamHandler{
		Base: base.New().SetName("stream-handler"),
	}
}

func (s *StreamHandler) Open(man *manifest.Manifest) {
	s.SetId(man.ID)
	if slices.Contains(man.Roles, "stream") {
		event.Subscribe(s)
	}
}

func (s *StreamHandler) Close() {
	event.Unsubscribe(s)
}

func (s *StreamHandler) Connect(writer iwriter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writer = writer
}

func (s *StreamHandler) Disconnect() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writer = nil
}

func (s *StreamHandler) OnStream(ctx role_event.IStreamContext) {
	sel := ctx.Selected()
	if sel != "" && sel != s.Id() {
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	raw := ctx.Raw()
	if s.writer != nil {
		s.writer.WriteRaw(raw)
	}
}
