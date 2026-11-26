package mycelium

import (
	"fmt"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"strings"
	"testing"
	"time"
)

func noResponse(t *testing.T, endpoint *pipeTestEndpoint) {
	t.Helper()
	select {
	case response := <-endpoint.responses:
		t.Fatalf("unexpected response delivered: %q", response.Message())
	case <-time.After(200 * time.Millisecond):
	}
}

func TestResponseOnlyAcceptedFromCommandOwner(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })

	m.OnMessage(message_event.Raw("source.read ~h", "caller"))
	pipeCall(t, endpoint)

	m.OnMessage(message_event.Raw("~h:source.read ok", "intruder"))
	noResponse(t, endpoint)

	m.OnMessage(message_event.Raw("~h:source.read ok", "source"))
	response := pipeResult(t, endpoint)
	if !strings.HasPrefix(response.Message(), "~h:source.read ok") {
		t.Fatalf("response = %q", response.Message())
	}
}

func TestSynchronizedResponseOnlyAcceptedFromCommandOwner(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })

	request := sync_event.Request("source.read ~s", "caller")
	done := make(chan struct{})
	go func() {
		m.OnSynchronizedRequest(request)
		close(done)
	}()
	pipeCall(t, endpoint)

	m.OnMessage(message_event.Raw("~s:source.read ok", "intruder"))
	select {
	case <-done:
		t.Fatalf("spoofed response completed the request: %v", request.Response())
	case <-time.After(200 * time.Millisecond):
	}

	m.OnMessage(message_event.Raw("~s:source.read ok", "source"))
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("owner response did not complete the request")
	}
	if request.Response() == nil || !strings.Contains(request.Response().Message(), " ok") {
		t.Fatalf("response = %v", request.Response())
	}
}

func TestNodeCannotAnswerPipeHandle(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })

	m.OnMessage(message_event.Raw("source.read ~h | target.write", "caller"))
	first := pipeCall(t, endpoint)

	for _, node := range []string{"source", "target", "intruder"} {
		m.OnMessage(message_event.Raw("~h:target.write ok", node))
	}
	noResponse(t, endpoint)

	m.OnMessage(message_event.Raw(fmt.Sprintf("~%s:source.read ok", first.Handle()), "source"))
	second := pipeCall(t, endpoint)
	m.OnMessage(message_event.Raw(fmt.Sprintf("~%s:target.write ok", second.Handle()), "target"))

	response := pipeResult(t, endpoint)
	if !strings.HasPrefix(response.Message(), "~h:target.write ") {
		t.Fatalf("response = %q", response.Message())
	}
}
