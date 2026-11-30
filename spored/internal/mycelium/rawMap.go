package mycelium

import (
	"slices"
	"spored/internal/base"
	manifest_event "spored/internal/event/manifest"
	"strings"
	"sync"
)

var _ manifest_event.IManifestAnnouncementHandler = (*rawMap)(nil)
var _ manifest_event.IManifestWithdrawalHandler = (*rawMap)(nil)

type rawMap struct {
	*base.Base
	mu        sync.RWMutex
	addresses map[string][]string
}

func newRawMap() *rawMap {
	return &rawMap{
		Base:      base.New().Set("mycelium", "raw-map"),
		addresses: make(map[string][]string),
	}
}

func (r *rawMap) IsRaw(message string) bool {
	fields := strings.Fields(message)
	if len(fields) == 0 {
		return false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.addresses[fields[0]]) > 0
}

func (r *rawMap) OnManifestAnnouncement(ctx manifest_event.IManifestAnnouncementContext) {
	man := ctx.Manifest()
	if !slices.Contains(man.Roles, "raw") {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, address := range commandAbbreviations(man.ID) {
		if !slices.Contains(r.addresses[address], man.ID) {
			r.addresses[address] = append(r.addresses[address], man.ID)
		}
	}
}

func (r *rawMap) OnManifestWithdrawal(ctx manifest_event.IManifestWithdrawalContext) {
	man := ctx.Manifest()
	if !slices.Contains(man.Roles, "raw") {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, address := range commandAbbreviations(man.ID) {
		remaining := slices.DeleteFunc(r.addresses[address], func(id string) bool {
			return id == man.ID
		})
		if len(remaining) == 0 {
			delete(r.addresses, address)
		} else {
			r.addresses[address] = remaining
		}
	}
}
