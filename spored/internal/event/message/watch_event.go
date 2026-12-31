package message_event

type IWatchContext interface {
	Message() string
	Destination() string
	Handled()
}

type IWatchHandler interface {
	OnWatch(ctx IWatchContext)
	Ids() []string
}

type watch struct {
	message     string
	destination string
	handled     bool
}

func Watch(msg, dest string) *watch {
	return &watch{message: msg, destination: dest}
}

func (w *watch) Message() string     { return w.message }
func (w *watch) Destination() string { return w.destination }
func (w *watch) Handled()            { w.handled = true }
func (w *watch) WasHandled() bool    { return w.handled }
