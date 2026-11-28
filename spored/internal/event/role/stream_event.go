package role_event

type IStreamContext interface {
	Raw() string
	Selected() string
}

type IStreamHandler interface {
	OnStream(ctx IStreamContext)
}

type stream struct {
	raw string
	selected string
}

func Stream(raw string) *stream {
	return &stream{
		raw: raw,
	}
}

func (s *stream) WithSelected(sel string) *stream {
	s.selected = sel
	return s
}

func (s *stream) Raw() string {
	return s.raw
}

func (s *stream) Selected() string {
	return s.selected
}
