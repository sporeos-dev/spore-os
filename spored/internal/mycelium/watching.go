package mycelium

import (
	"slices"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	"spored/internal/permission"
	"spored/internal/utilities/error"
	"spored/internal/utilities/message"
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"strings"
	"sync"
)

type watching struct {
	*base.Base
	allowance    *permission.Allowance
	handles      *handleMap
	capabilities *commandMap
	mu           sync.Mutex
	watches      map[string]*watchHandle
}

type watchHandle struct {
	origin   string
	provider string
	command  string
	active   bool
}

func newWatch(allowance *permission.Allowance, handles *handleMap) *watching {
	return &watching{
		Base:         base.New().Set("mycelium", "watching"),
		allowance:    allowance,
		handles:      handles,
		capabilities: newCommandMap(),
		watches:      make(map[string]*watchHandle),
	}
}

func (w *watching) OnManifestAnnouncement(ctx manifest_event.IManifestAnnouncementContext) {
	man := ctx.Manifest()
	w.capabilities.mu.Lock()
	defer w.capabilities.mu.Unlock()
	for _, watch := range man.Watches {
		w.capabilities.register(man.ID+"."+watch.Name, man.ID, nil)
	}
}

func (w *watching) OnManifestWithdrawal(ctx manifest_event.IManifestWithdrawalContext) {
	man := ctx.Manifest()
	w.capabilities.mu.Lock()
	defer w.capabilities.mu.Unlock()
	for _, watch := range man.Watches {
		w.capabilities.withdraw(man.ID+"."+watch.Name, man.ID)
	}
}

func (w *watching) receive(raw string, origin string) {
	frame, ok := cparser.ParseAndValidate(raw)
	if !ok {
		return
	}
	for _, key := range []string{"cast", "capture"} {
		if _, present := frame.Args[key]; present || hasReservedArgument(raw, key) {
			witness.Error(error.ReservedLanguage, error.Mycelium, "hub-reserved argument supplied", out.Pair("argument", key))
			if frame.Type == cparser.TypeWatchAttach {
				watchAttachError(frame, origin, error.ReservedLanguage, key+" is hub-reserved")
			}
			return
		}
	}

	switch frame.Type {
	case cparser.TypeWatchAttach:
		w.attach(raw, origin, frame)
	case cparser.TypeWatchDetach, cparser.TypeWatchEmit, cparser.TypeWatchEnd:
		destination, ok := w.route(frame, origin)
		if ok {
			forwardWatch(raw, destination)
		}
	default:
		witness.Error(error.Malformed, error.Mycelium, "unknown watch frame")
	}
}

func (w *watching) attach(raw, origin string, frame cparser.ParsedMessage) {
	node, fqName, ok := w.capabilities.retrieveNodeAndFqName(frame.Command)
	if !ok {
		watchAttachError(frame, origin, error.Missing, "unknown or ambiguous watch")
		return
	}
	// Treat the capability as the subject when scanning for permission fields.
	request := strings.TrimLeft(raw[len("watch "):], " ")
	request = strings.TrimLeft(strings.TrimPrefix(request, "attach"), " ")
	_, requester, _ := deconstructOrigin(origin)
	if !w.allowance.Can(requester, fqName, request) {
		watchAttachError(frame, origin, error.NotPermitted, "not allowed")
		return
	}
	// Reserve the handle without an ordinary responder, as with pipes.
	if !w.handles.mapHandle(frame.Handle, origin, "") {
		watchAttachError(frame, origin, error.Collision, "handle collision")
		return
	}
	w.mu.Lock()
	w.watches[frame.Handle] = &watchHandle{origin: origin, provider: node, command: frame.Command}
	w.mu.Unlock()

	request = strings.TrimRight(message.RemoveFlag(request, "request.permission"), " ")
	payload := strings.TrimRight(strings.TrimSuffix(request, "~"+frame.Handle), " ")
	cast := out.Pair("cast", origin).String()
	if !forwardWatch("watch attach "+payload+" "+cast+" ~"+frame.Handle, node) {
		w.mu.Lock()
		w.release(frame.Handle)
		w.mu.Unlock()
		watchAttachError(frame, origin, error.ConnectionFailure, "watch provider not connected")
	}
}

// receiveResponse handles the ordinary ok/error reply to a watch attach.
func (w *watching) receiveResponse(raw, handle, origin string) bool {
	w.mu.Lock()
	entry := w.watches[handle]
	w.mu.Unlock()
	if entry == nil {
		return false
	}
	if origin != entry.provider {
		witness.Error(error.NotPermitted, error.Mycelium, "watch reply from unexpected node", out.Pair("handle", handle))
		return true
	}
	frame, ok := cparser.ParseAndValidate(raw)
	if !ok || !ensureNoCapture(raw) {
		return true
	}
	if frame.Type != cparser.TypeResponse || frame.Command != entry.command {
		witness.Error(error.Malformed, error.Mycelium, "invalid watch attach reply", out.Pair("handle", handle))
		return true
	}

	w.mu.Lock()
	if w.watches[handle] != entry || entry.active {
		w.mu.Unlock()
		witness.Error(error.NotApplicable, error.Mycelium, "watch is not awaiting an attach reply", out.Pair("handle", handle))
		return true
	}
	if slices.Contains(frame.Flags, "ok") {
		entry.active = true
	} else {
		w.release(handle)
	}
	w.mu.Unlock()

	_, _, actor := deconstructOrigin(entry.origin)
	event.Dispatch().Response.Notify(message_event.Response(raw, origin, handle, actor))
	return true
}

func (w *watching) route(frame cparser.ParsedMessage, origin string) (string, bool) {
	w.mu.Lock()
	entry := w.watches[frame.Handle]
	switch {
	case entry == nil:
		w.mu.Unlock()
		witness.Error(error.Missing, error.Mycelium, "watch handle not found", out.Pair("handle", frame.Handle))
		return "", false
	case !entry.active:
		w.mu.Unlock()
		witness.Error(error.NotApplicable, error.Mycelium, "watch is not active", out.Pair("handle", frame.Handle))
		return "", false
	case frame.Type == cparser.TypeWatchDetach && origin == entry.origin:
		w.mu.Unlock()
		return entry.provider, true
	case frame.Type != cparser.TypeWatchDetach && origin == entry.provider:
		if frame.Type == cparser.TypeWatchEnd {
			w.release(frame.Handle)
		}
		w.mu.Unlock()
		_, _, actor := deconstructOrigin(entry.origin)
		return actor, true
	default:
		w.mu.Unlock()
		witness.Error(error.NotPermitted, error.Mycelium, "unexpected watch sender", out.Pair("handle", frame.Handle))
		return "", false
	}
}

func (w *watching) release(handle string) {
	delete(w.watches, handle)
	w.handles.deleteHandle(handle)
}

func watchAttachError(frame cparser.ParsedMessage, origin string, code error.Code, what string) {
	_, _, actor := deconstructOrigin(origin)
	event.Dispatch().Response.Notify(message_event.ResponseError(code, error.Mycelium, what, frame.Handle, frame.Command, actor))
}

func forwardWatch(raw, destination string) bool {
	ctx := message_event.Watch(raw, destination)
	event.Dispatch().Watch.Notify(ctx)
	if !ctx.WasHandled() {
		witness.Error(error.ConnectionFailure, error.Mycelium, "watch destination not connected", out.Pair("node", destination))
		return false
	}
	return true
}
