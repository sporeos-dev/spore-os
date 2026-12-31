package mutate_node

import (
	"spored/internal/base"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	"sync"
)

var _ message_event.IMutateHandler = (*MutateHandler)(nil)

type iwriter interface {
	WriteMessage(string)
}

type MutateHandler struct {
	*base.Base
	mu     sync.RWMutex
	writer iwriter
}

func New() *MutateHandler {
	return &MutateHandler{Base: base.New().SetName("mutate-handler")}
}

func (m *MutateHandler) Open(id string) {
	m.Base.SetId(id)
	event.Subscribe(m)
}

func (m *MutateHandler) Close() {
	event.Unsubscribe(m)
	m.Disconnect()
}

func (m *MutateHandler) Connect(writer iwriter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writer = writer
}

func (m *MutateHandler) Disconnect() {
	m.Connect(nil)
}

func (m *MutateHandler) OnMutate(ctx message_event.IMutateContext) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.writer == nil {
		return
	}
	m.writer.WriteMessage(ctx.Message())
	ctx.Handled()
}

func (m *MutateHandler) Ids() []string {
	return []string{m.Id()}
}
