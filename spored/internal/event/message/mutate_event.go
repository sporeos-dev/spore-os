package message_event

type IMutateContext interface {
	Message() string
	Destination() string
	Handled()
}

type IMutateHandler interface {
	OnMutate(ctx IMutateContext)
	Ids() []string
}

type mutate struct {
	message     string
	destination string
	handled     bool
}

func Mutate(msg, dest string) *mutate {
	return &mutate{message: msg, destination: dest}
}

func (m *mutate) Message() string     { return m.message }
func (m *mutate) Destination() string { return m.destination }
func (m *mutate) Handled()            { m.handled = true }
func (m *mutate) WasHandled() bool    { return m.handled }
