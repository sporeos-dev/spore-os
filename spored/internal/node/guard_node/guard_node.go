package guard_node

import (
	"spored/internal/base"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	"sync"
)

var _ message_event.IGuardHandler = (*GuardHandler)(nil)

type iwriter interface {
	WriteMessage(string)
}

type GuardHandler struct {
	*base.Base
	mu     sync.RWMutex
	writer iwriter
}

func New() *GuardHandler {
	return &GuardHandler{Base: base.New().SetName("guard-handler")}
}

func (g *GuardHandler) Open(id string) {
	g.Base.SetId(id)
	event.Subscribe(g)
}

func (g *GuardHandler) Close() {
	event.Unsubscribe(g)
	g.Disconnect()
}

func (g *GuardHandler) Connect(writer iwriter) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.writer = writer
}

func (g *GuardHandler) Disconnect() {
	g.Connect(nil)
}

func (g *GuardHandler) OnGuard(ctx message_event.IGuardContext) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.writer == nil {
		return
	}
	g.writer.WriteMessage(ctx.Message())
	ctx.Handled()
}

func (g *GuardHandler) Ids() []string {
	return []string{g.Id()}
}
