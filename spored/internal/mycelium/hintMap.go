package mycelium

import (
	"maps"
	"slices"
	"spored/internal/base"
	manifest_event "spored/internal/event/manifest"
	"strings"
	"sync"
)

var _ manifest_event.IManifestAnnouncementHandler = (*hintMap)(nil)
var _ manifest_event.IManifestWithdrawalHandler = (*hintMap)(nil)

type hintMap struct {
	*base.Base
	mu             sync.RWMutex
	subjectsByNode map[string]map[string]struct{}
	providers      map[string]bool
}

func newHintMap() *hintMap {
	return &hintMap{
		Base:           base.New().Set("mycelium", "hint-map"),
		subjectsByNode: make(map[string]map[string]struct{}),
		providers:      make(map[string]bool),
	}
}

func (hm *hintMap) nodeIDs() []string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return slices.Sorted(maps.Keys(hm.subjectsByNode))
}

func (hm *hintMap) isProvider(id string) bool {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	return hm.providers[id]
}

func (hm *hintMap) resolveNodeID(token string) string {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	if _, ok := hm.subjectsByNode[token]; ok {
		return token
	}
	suffix := "." + token
	var owner string
	for id, subjects := range hm.subjectsByNode {
		for name := range subjects {
			if name == token || strings.HasSuffix(name, suffix) {
				if owner != "" {
					return ""
				}
				owner = id
			}
		}
	}
	return owner
}

func (hm *hintMap) OnManifestAnnouncement(ctx manifest_event.IManifestAnnouncementContext) {
	man := ctx.Manifest()
	subjects := make(map[string]struct{}, len(man.Api))
	if slices.Contains(man.Roles, "raw") {
		subjects[man.ID] = struct{}{}
	}
	for _, cmd := range man.Api {
		subjects[man.ID+"."+cmd.Name] = struct{}{}
	}

	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.subjectsByNode[man.ID] = subjects
	hm.providers[man.ID] = slices.Contains(man.Roles, "hint")
}

func (hm *hintMap) OnManifestWithdrawal(ctx manifest_event.IManifestWithdrawalContext) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	delete(hm.subjectsByNode, ctx.Manifest().ID)
	delete(hm.providers, ctx.Manifest().ID)
}
