package mycelium

import (
	"slices"
	"spored/internal/base"
	manifest_event "spored/internal/event/manifest"
	"strings"
	"sync"
)

var _ manifest_event.IManifestAnnouncementHandler = (*ioMap)(nil)
var _ manifest_event.IManifestWithdrawalHandler = (*ioMap)(nil)

type ioMap struct {
	*base.Base
	mu sync.RWMutex
	ios map[string][]string
}

func newIoMap() *ioMap {
	return &ioMap{
		Base: base.New().Set("mycelium", "io-map"),
		ios: make(map[string][]string),
	}
}

// returns node-has, shell-has
func (io *ioMap) Has(cmd, node string) (bool, bool) {
	io.mu.RLock()
	defer io.mu.RUnlock()
	if io.ios[cmd] == nil {
		return false, false
	}

	nodeHas := slices.Contains(io.ios[cmd], node)
	shellHas := slices.Contains(io.ios[cmd], "dev.sporeos.shell")
	
	return nodeHas, shellHas
}

// manifest announcement 
func (io *ioMap) OnManifestAnnouncement(ctx manifest_event.IManifestAnnouncementContext) {
	io.mu.Lock()
	defer io.mu.Unlock()

	man := ctx.Manifest()

	if !slices.Contains(man.Roles, "io") {
		return
	}

	for _, command := range man.Api {
		if strings.HasPrefix(command.Name, "io.") {
			if slices.Contains(io.ios[command.Name], man.ID) {
				continue
			}
			io.ios[command.Name] = append(io.ios[command.Name], man.ID)
		}
	}
}

// manifest withdrawal
func (io *ioMap) OnManifestWithdrawal(ctx manifest_event.IManifestWithdrawalContext) {
	io.mu.Lock()
	defer io.mu.Unlock()

	man := ctx.Manifest()

	if !slices.Contains(man.Roles, "io") {
		return
	}

	for _, command := range man.Api {
		if strings.HasPrefix(command.Name, "io.") {
			ios := io.ios[command.Name]
			for i, id := range ios {
				if id == man.ID {
					io.ios[command.Name] = append(ios[:i], ios[i+1:]...)
					break
				}
			}
		}
	}
}