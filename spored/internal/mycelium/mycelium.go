package mycelium

import (
	"spored/internal/base"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	role_event "spored/internal/event/role"
	sync_event "spored/internal/event/sync"
	"spored/internal/permission"
	"spored/internal/utilities/await"
	"spored/internal/utilities/error"
	"spored/internal/utilities/message"
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"strings"
	"time"
)

const defaultTimeout = 12 * time.Second

type Mycelium struct {
	*base.Base
	handles   *handleMap
	commands  *commandMap
	topics    *topics
	pending   *await.Pending
	allowance *permission.Allowance
	streams   *streamMap
	io        *ioMap
	raw       *rawMap
	hints     *hintMap
	watching  *watching
	guards    *guards
	mutators  *mutators
}

func New() *Mycelium {
	allowance := permission.New()
	handles := newHandleMap()
	return &Mycelium{
		Base:      base.New().SetName("mycelium"),
		handles:   handles,
		commands:  newCommandMap(),
		topics:    newTopics(),
		pending:   await.New(error.Mycelium).WithTimeout(defaultTimeout),
		allowance: allowance,
		streams:   newStreamMap(),
		io:        newIoMap(),
		raw:       newRawMap(),
		hints:     newHintMap(),
		watching:  newWatch(allowance, handles),
		guards:    newGuards(),
		mutators:  newMutators(),
	}
}

func (m *Mycelium) Open() {
	event.Subscribe(m)
	event.Subscribe(m.handles)
	event.Subscribe(m.commands)
	event.Subscribe(m.topics)
	m.allowance.Open()
	event.Subscribe(m.streams)
	event.Subscribe(m.io)
	event.Subscribe(m.raw)
	event.Subscribe(m.hints)
	event.Subscribe(m.watching)
	event.Subscribe(m.guards)
	event.Subscribe(m.mutators)
}

func (m *Mycelium) Close() {
	event.Unsubscribe(m.handles)
	event.Unsubscribe(m.commands)
	event.Unsubscribe(m.topics)
	m.allowance.Close()
	event.Unsubscribe(m.streams)
	event.Unsubscribe(m.io)
	event.Unsubscribe(m.raw)
	event.Unsubscribe(m.hints)
	event.Unsubscribe(m.watching)
	event.Unsubscribe(m.guards)
	event.Unsubscribe(m.mutators)
	event.Unsubscribe(m)
}

func (m *Mycelium) Load() bool {
	return m.allowance.Load()
}

func (m *Mycelium) OnMessage(ctx message_event.IMessageContext) {

	raw := ctx.Message()
	origin := ctx.Origin()

	// allows nodes to set themselves up in case they haven't yet
	event.Dispatch().BeforeMessage.Notify()

	// check for raw
	isRaw := m.raw.IsRaw(raw)

	// hint
	if strings.HasPrefix(raw, "?") {

		response := m.handleHint(raw, origin)
		if response != nil {
			event.Dispatch().Response.Notify(response)
		}

	} else if !isRaw && isGuardFrame(raw) {

		witness.Incoming(raw, origin)
		witness.Error(error.NotPermitted, error.Policy, "guard checks are hub-only")

	} else if !isRaw && isMutateFrame(raw) {

		witness.Incoming(raw, origin)
		witness.Error(error.NotPermitted, error.Policy, "mutations are hub-only")

		// pipe message
	} else if !isRaw && len(splitPipe(raw)) > 1 {

		witness.Incoming(raw, origin)
		m.startPipe(raw, origin)

		// watchers start with watch
	} else if !isRaw && strings.HasPrefix(raw, "watch ") {

		witness.Incoming(raw, origin)
		m.watching.receive(raw, origin)

		// witnessing starts with witness
	} else if !isRaw && strings.HasPrefix(raw, "witness ") { // witnessing starts with 'witness'

		msg := strings.TrimPrefix(raw, "witness ")
		witness.Node(msg, origin)

		// publishing starts with publish
	} else if !isRaw && strings.HasPrefix(raw, "publish") { // pub/sub starts with 'publish'

		witness.Incoming(raw, origin)
		if !ensureNoCast(raw) {
			return
		}

		raw = strings.TrimPrefix(raw, "publish ")

		topic, ok := extractTopic(raw)
		if !ok {
			// nothing to respond
			return
		}

		subs, ok := m.topics.retrieveSubs(topic, origin)
		if !ok {
			// nothing to respond
			return
		}

		for _, sub := range subs {
			broadcast := message_event.Broadcast(raw, origin, topic, sub)
			event.Dispatch().Broadcast.Notify(broadcast)
		}

	} else if strings.HasPrefix(raw, "~") { // response starts with a handle

		witness.Incoming(raw, origin)
		handle, ok := extractHandleFromResponse(raw)
		if !ok {
			// no handle
			// cannot respond
			return
		}
		if m.watching.receiveResponse(raw, handle, origin) {
			return
		}

		ok = m.handles.checkHandle(handle, origin)
		if !ok {
			witness.Error(error.NotPermitted, error.Mycelium, "bad handle/origin match")
			return
		}

		state, sub, ok := extractStreamInfo(raw)
		if !ok {
			m.streams.forceBadFrame(handle)
			return
		}

		if state != streamChunk && state != streamNone && !ensureNoCapture(raw) {
			return
		}

		// check && handle for streams
		switch state {
		case streamOpen:
			cap := sub
			fields, ok := extractStreamFields(raw)
			if !ok {
				return
			}
			dest, ok := m.handles.getRequester(handle)
			if !ok {
				witness.Error(error.Missing, error.Mycelium, "no destination while opening stream")
				return
			}
			ok = m.streams.openHandle(handle, cap, raw, dest)
			if !ok {
				return
			}
			for _, field := range fields {
				dest, ok = m.streams.openField(handle, field)
				if !ok {
					return
				}
			}

			stream := role_event.Stream(raw).WithSelected(dest)
			event.Dispatch().Stream.Notify(stream)
			return

		case streamChunk:
			field := sub
			dest, ok := m.streams.appendChunk(handle, field, raw)
			if !ok {
				return
			}

			stream := role_event.Stream(raw).WithSelected(dest)
			event.Dispatch().Stream.Notify(stream)
			return

		case streamClose:
			field := sub
			dest, ok := m.streams.closeField(handle, field)
			if !ok {
				return
			}

			stream := role_event.Stream(raw).WithSelected(dest)
			event.Dispatch().Stream.Notify(stream)
			return

		case streamNone:
			applicable, resRaw, ok := m.streams.completeHandle(handle, raw)
			if !applicable {
				break
			} else if !ok {
				destination, ok := m.handles.consumeHandle(handle, origin)
				if !ok {
					return
				}

				response := message_event.Response(
					resRaw,
					"dev.sporeos.SPORE",
					handle,
					destination)
				if m.pending.Has(handle) {
					m.pending.Receive(response)
				} else {
					event.Dispatch().Response.Notify(response)
				}
				return
			}

			raw = resRaw
		}

		if !ensureNoCapture(raw) {
			return
		}

		destination, ok := m.handles.consumeHandle(handle, origin)
		if !ok {
			// handle not found
			// cannot respond
			return
		}

		response := message_event.Response(raw, origin, handle, destination)
		if m.pending.Has(handle) {
			m.pending.Receive(response)
		} else {
			event.Dispatch().Response.Notify(response)
		}

	} else { // fallback to request

		origin, requester, actor := deconstructOrigin(origin)
		witness.Incoming(raw, origin)

		if isRaw {
			rawReshaped, ok := shapeRawRequest(raw)
			if !ok {
				return
			}
			raw = rawReshaped
		}
		handle, ok := extractHandleFromRequest(raw)
		if !ok {
			// no handle
			// cannot respond
			return
		}

		command, ok := extractCommandFromRequest(raw)
		if !ok {
			reserr := message_event.ResponseError(error.Malformed, error.Mycelium, "bad command", handle, "n/a", actor)
			event.Dispatch().Response.Notify(reserr)
			return
		}

		// handle io role special cases
		if strings.HasPrefix(command, "io.") {
			nodeHas, shellHas := m.io.Has(command, requester)
			// first step, confirm to requester
			if nodeHas {

				fq := requester + "." + command
				raw = strings.Replace(raw, command, fq, 1)
				command = fq

				// second step, confirm to shell
			} else if shellHas {

				fq := "dev.sporeos.shell." + command
				raw = strings.Replace(raw, command, fq, 1)
				command = fq
			}

			// otherwise continue through regular handling
		}

		if !ensureNoCast(raw) {
			reserr := message_event.ResponseError(error.ReservedLanguage, error.Mycelium, "cast is hub-reserved", handle, command, actor)
			event.Dispatch().Response.Notify(reserr)
			return
		}

		node, fqName, ok := m.commands.retrieveNodeAndFqName(command)
		if !ok {
			reserr := message_event.ResponseError(error.Missing, error.Mycelium, "unknown command", handle, command, actor)
			event.Dispatch().Response.Notify(reserr)
			return
		}
		if isRaw {
			raw = fqName + raw[len(command):]
		}

		if !m.allowance.Can(requester, fqName, raw) {
			reserr := message_event.ResponseError(error.NotPermitted, error.Mycelium, "not allowed", handle, command, actor)
			event.Dispatch().Response.Notify(reserr)
			return
		}

		request := message_event.Request(message.RemoveFlag(raw, "request.permission"), origin, fqName, node, handle)
		mutator, conflict := m.mutators.provider(fqName)
		if conflict {
			event.Dispatch().Response.Notify(message_event.ResponseError(error.Collision, error.Policy, "multiple mutators for capability", handle, command, actor))
			return
		}
		providers := m.guards.providers(fqName)
		forward := func(request message_event.IRequestContext) {
			if !m.handles.mapHandle(handle, origin, node) {
				reserr := message_event.ResponseError(error.Collision, error.Mycelium, "handle collision", handle, command, actor)
				event.Dispatch().Response.Notify(reserr)
				return
			}
			event.Dispatch().Request.Notify(request)
		}
		if mutator == "" && len(providers) == 0 {
			forward(request)
		} else {
			go func() {
				if mutator != "" {
					request = m.mutateRequest(request, mutator)
					if request == nil {
						event.Dispatch().Response.Notify(message_event.ResponseError(error.NotPermitted, error.Policy, "mutation did not complete", handle, command, actor))
						return
					}
				}
				if len(providers) > 0 && !m.approveGuardedRequest(request, providers) {
					event.Dispatch().Response.Notify(message_event.ResponseError(error.NotPermitted, error.Policy, "guard did not allow request", handle, command, actor))
					return
				}
				forward(request)
			}()
		}
	}
}

func (m *Mycelium) OnSynchronizedRequest(ctx sync_event.ISynchronizedRequestContext) {
	raw := ctx.Message()
	isRaw := m.raw.IsRaw(raw)

	if strings.HasPrefix(raw, "?") {

		res := message_event.ResponseError(error.NotApplicable, error.Mycelium, "hint does not support synchronized requests", "n/a", "n/a", "n/a")
		ctx.Respond(res)

	} else if !isRaw && isGuardFrame(raw) {

		ctx.Respond(message_event.ResponseError(error.NotPermitted, error.Policy, "guard checks are hub-only", "n/a", "n/a", "n/a"))

	} else if !isRaw && isMutateFrame(raw) {

		ctx.Respond(message_event.ResponseError(error.NotPermitted, error.Policy, "mutations are hub-only", "n/a", "n/a", "n/a"))

	} else if !isRaw && strings.HasPrefix(raw, "watch ") {

		res := message_event.ResponseError(error.NotApplicable, error.Mycelium, "watch does not support synchronized requests", "n/a", "n/a", "n/a")
		ctx.Respond(res)

	} else if !isRaw && len(splitPipe(raw)) > 1 {

		res := message_event.ResponseError(error.NotApplicable, error.Mycelium, "pipe does not support synchronized requests", "n/a", "n/a", "n/a")
		ctx.Respond(res)

	} else if !isRaw && strings.HasPrefix(raw, "witness") {

		res := message_event.ResponseError(error.NotApplicable, error.Mycelium, "witness does not support synchronized requests", "n/a", "n/a", "n/a")
		ctx.Respond(res)

	} else if !isRaw && strings.HasPrefix(raw, "publish") {

		res := message_event.ResponseError(error.NotApplicable, error.Mycelium, "publish does not support synchronized requests", "n/a", "n/a", "n/a")
		ctx.Respond(res)

	} else if strings.HasPrefix(raw, "~") {

		res := message_event.ResponseError(error.NotApplicable, error.Mycelium, "response not supported", "n/a", "n/a", "n/a")
		ctx.Respond(res)

	} else {

		origin, requester, actor := deconstructOrigin(ctx.Origin())
		witness.Spore(raw, out.Pair("origin", origin))

		if isRaw {
			rawReshaped, ok := shapeRawRequest(raw)
			if !ok {
				res := message_event.ResponseError(error.Malformed, error.Mycelium, "bad raw request", "n/a", "n/a", actor)
				ctx.Respond(res)
				return
			}
			raw = rawReshaped
		}
		handle, ok := extractHandleFromRequest(raw)
		if !ok {
			res := message_event.ResponseError(error.Malformed, error.Mycelium, "bad handle", "n/a", "n/a", actor)
			ctx.Respond(res)
			return
		}

		command, ok := extractCommandFromRequest(raw)
		if !ok {
			res := message_event.ResponseError(error.Malformed, error.Mycelium, "bad command", handle, "n/a", actor)
			ctx.Respond(res)
			return
		}

		// handle io role special cases
		if strings.HasPrefix(command, "io.") {
			nodeHas, shellHas := m.io.Has(command, requester)
			// first step, confirm to requester
			if nodeHas {

				fq := requester + "." + command
				raw = strings.Replace(raw, command, fq, 1)
				command = fq

				// second step, confirm to shell
			} else if shellHas {

				fq := "dev.sporeos.shell." + command
				raw = strings.Replace(raw, command, fq, 1)
				command = fq
			}

			// otherwise continue through regular handling
		}

		if !ensureNoCast(raw) {
			res := message_event.ResponseError(error.ReservedLanguage, error.Mycelium, "cast is hub-reserved", handle, command, actor)
			ctx.Respond(res)
			return
		}

		node, fqCmd, ok := m.commands.retrieveNodeAndFqName(command)
		if !ok {
			res := message_event.ResponseError(error.Missing, error.Mycelium, "unknown command", handle, command, actor)
			ctx.Respond(res)
			return
		}
		if isRaw {
			raw = fqCmd + raw[len(command):]
		}

		if !m.allowance.Can(requester, fqCmd, raw) {
			res := message_event.ResponseError(error.NotPermitted, error.Mycelium, "not allowed", handle, command, actor)
			ctx.Respond(res)
			return
		}

		request := message_event.Request(message.RemoveFlag(raw, "request.permission"), origin, fqCmd, node, handle)
		mutator, conflict := m.mutators.provider(fqCmd)
		if conflict {
			ctx.Respond(message_event.ResponseError(error.Collision, error.Policy, "multiple mutators for capability", handle, command, actor))
			return
		}
		providers := m.guards.providers(fqCmd)
		if mutator != "" {
			request = m.mutateRequest(request, mutator)
			if request == nil {
				ctx.Respond(message_event.ResponseError(error.NotPermitted, error.Policy, "mutation did not complete", handle, command, actor))
				return
			}
		}
		if len(providers) > 0 && !m.approveGuardedRequest(request, providers) {
			ctx.Respond(message_event.ResponseError(error.NotPermitted, error.Policy, "guard did not allow request", handle, command, actor))
			return
		}
		if !m.handles.mapHandle(handle, origin, node) {
			res := message_event.ResponseError(error.Collision, error.Mycelium, "handle collision", handle, command, actor)
			ctx.Respond(res)
			return
		}
		var timeout *time.Duration
		timeoutModule := error.Mycelium
		timed, async := ctx.(interface{ TimeoutOverride() *time.Duration })
		if async {
			timeout = timed.TimeoutOverride()
			timeoutModule = error.Pipe
		}

		ctx.Respond(m.awaitRequest(request, timeout, timeoutModule, command, actor, async))
	}
}

func (m *Mycelium) awaitRequest(request message_event.IRequestContext, timeout *time.Duration, module error.Module, command, actor string, async bool) message_event.IResponseContext {
	return m.awaitDispatch(request.Handle(), timeout, module, command, actor, async, func() {
		event.Dispatch().Request.Notify(request)
	})
}

func (m *Mycelium) awaitDispatch(handle string, timeout *time.Duration, module error.Module, command, actor string, async bool, dispatch func()) message_event.IResponseContext {
	ch := m.pending.Await(handle)
	if async {
		go dispatch()
	} else {
		dispatch()
	}
	response, ok := m.pending.WaitForTimeout(handle, ch, timeout)
	if !ok {
		m.handles.deleteHandle(handle)
		return message_event.ResponseError(error.Timeout, module, "wait timed out", handle, command, actor)
	}
	return response
}
