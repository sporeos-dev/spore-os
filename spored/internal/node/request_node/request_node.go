package request_node

import (
	"fmt"
	"slices"
	"spored/internal/base"
	"spored/internal/event"
	hint_event "spored/internal/event/hint"
	message_event "spored/internal/event/message"
	"spored/internal/hyphae"
	"spored/internal/manifest"
	"spored/internal/spore"
	"spored/internal/utilities/await"
	"spored/internal/utilities/error"
	"spored/internal/witness"
	"strings"
	"sync"
	"time"
)

var _ message_event.IRequestHandler = (*RequestHandler)(nil)

const pendingTimeout = time.Second * 5

type iwriter interface {
	WriteMessage(s string)
}

type RequestHandler struct {
	*base.Base
	mu       sync.RWMutex
	manifest *manifest.Manifest
	writer   iwriter
	api      []string

	pending *await.Pending
}

func New() *RequestHandler {
	return &RequestHandler{
		Base:    base.New().SetName("request-handler"),
		api:     []string{},
		pending: await.New(error.Node).WithTimeout(pendingTimeout),
	}
}

func (r *RequestHandler) Open(manifest *manifest.Manifest) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.manifest = manifest
	r.Base.SetId(manifest.ID)

	if slices.Contains(manifest.Roles, "raw") {
		r.api = append(r.api, manifest.ID)
	}
	if slices.Contains(manifest.Roles, "hint") {
		r.api = append(r.api, manifest.ID+".hint")
	}
	for _, command := range r.manifest.Api {
		fqName := r.manifest.ID + "." + command.Name
		r.api = append(r.api, fqName)
	}

	event.Subscribe(r)
}

func (r *RequestHandler) Connect(writer iwriter) {
	r.mu.Lock()
	r.writer = writer
	r.mu.Unlock()
}

// the node announces READY once its setup is done, which is what completes a lazy launch
func (r *RequestHandler) OnNodeReady(id string) {
	r.mu.RLock()
	mine := r.manifest != nil && r.manifest.ID == id
	r.mu.RUnlock()

	if mine && r.pending.Has("lazy") {
		r.pending.Resolve("lazy")
	}
}

func (r *RequestHandler) Disconnect() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.writer = nil
}

func (r *RequestHandler) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()

	event.Unsubscribe(r)
	r.manifest = nil
	r.writer = nil
	r.api = nil
}

func (r *RequestHandler) OnRequest(ctx message_event.IRequestContext) {
	r.mu.RLock()
	man := r.manifest
	connected := r.writer != nil
	r.mu.RUnlock()
	if man == nil {
		return
	}
	provider := ctx.Command() == man.ID+".hint" && slices.Contains(man.Roles, "hint")
	delegated := strings.HasPrefix(ctx.Cast(), hint_event.ProviderActor+":")
	if provider != delegated || (provider && ctx.Node() != man.ID) {
		return
	}

	respondWithError := func(ctx message_event.IRequestContext, code error.Code, what string) {
		witness.Error(code, error.Node, what)
		raw := fmt.Sprintf("~%s:%s error code=%s.%s what='%s'", ctx.Handle(), ctx.Command(), string(code), string(error.Node), what)
		response := message_event.Raw(raw, "dev.sporeos.SPORE")
		event.Dispatch().Message.Notify(response)
	}

	// handle lazy launch
	if !connected {
		if man.Launch == manifest.Lazy {
			if r.pending.Has("lazy") {
				respondWithError(ctx, error.Collision, "lazy launch already in progress")
				return
			}
			ch := r.pending.Await("lazy")
			if man.Namespace == manifest.Hyphae {
				ok := hyphae.Hspawn(man.GetBinaryPath())
				if !ok {
					r.pending.Delete("lazy")
					respondWithError(ctx, error.ConnectionFailure, "lazy hyphae spawn failure")
					return
				}
			} else { // manifest.Spore
				ok := spore.NodeSpawn(man.ID)
				if !ok {
					r.pending.Delete("lazy")
					respondWithError(ctx, error.ConnectionFailure, "lazy spore spawn failure")
					return
				}
			}
			_, ok := r.pending.WaitFor("lazy", ch)
			if !ok {
				respondWithError(ctx, error.Timeout, "lazy launch failed")
				return
			}

		} else {
			respondWithError(ctx, error.ConnectionFailure, "not connected")
			return
		}
	}

	raw := fmt.Sprintf(
		`%s cast=%s`,
		ctx.Message(),
		ctx.Cast())

	r.mu.RLock()
	if r.writer == nil {
		r.mu.RUnlock()
		respondWithError(ctx, error.ConnectionFailure, "not connected")
		return
	}
	defer r.mu.RUnlock()
	r.writer.WriteMessage(raw)
}

func (r *RequestHandler) Api() []string {
	return r.api
}
