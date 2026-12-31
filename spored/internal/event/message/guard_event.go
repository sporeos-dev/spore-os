package message_event

type IGuardContext interface {
	Message() string
	Destination() string
	Handled()
}

type IGuardHandler interface {
	OnGuard(ctx IGuardContext)
	Ids() []string
}

type guard struct {
	message     string
	destination string
	handled     bool
}

func Guard(msg, dest string) *guard {
	return &guard{message: msg, destination: dest}
}

func (g *guard) Message() string     { return g.message }
func (g *guard) Destination() string { return g.destination }
func (g *guard) Handled()            { g.handled = true }
func (g *guard) WasHandled() bool    { return g.handled }
