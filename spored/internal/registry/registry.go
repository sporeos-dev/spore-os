// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package registry

import (
	"os"
	"sync"

	"spored/internal/base"
	"spored/internal/event"
	node_event "spored/internal/event/node"
	registry_event "spored/internal/event/registry"
	"spored/internal/hyphae"
	"spored/internal/manifest"
	"spored/internal/pal"
	reg_el "spored/internal/registry/element"
	"spored/internal/utilities/error"
	"spored/internal/utilities/file"
	"spored/internal/utilities/out"
	"spored/internal/witness"

	"gopkg.in/yaml.v3"
)

var _ node_event.INodeInstallationHandler = (*Registry)(nil)
var _ node_event.INodeUninstallationHandler = (*Registry)(nil)

type Registry struct {
	*base.Base
	mu       sync.RWMutex
	path     string
	Version  int        `yaml:"version"`
	Elements []*reg_el.Element `yaml:"nodes"`
}

func New() *Registry {
	
	reg := &Registry{
		Base: base.New().SetName("registry"),
		path: pal.FileRegistry(),
	}
	
	return reg
}

func (r *Registry) Open() {
	event.Subscribe(r)
}

func (r *Registry) Close() {
	event.Unsubscribe(r)
}

func (r *Registry) Load() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.load()
}

func (r *Registry) load() bool {
	
	data, err := os.ReadFile(r.path)
	if err != nil {
		witness.Error(
			error.Missing,
			error.Registry,
			"unable to read registry",
			out.Pair("err", err.Error()))
		return false
	}

	err = yaml.Unmarshal(data, r)
	if err != nil {
		witness.Error(
			error.Malformed,
			error.Registry,
			"unable to parse registry",
			out.Pair("err", err.Error()))
		return false
	}
	
	for _, el := range r.Elements {
		if el == nil {
			continue
		}
			
		el.Binary = file.ExecutablePath(el.Binary)
		ctx := registry_event.New(el)
		event.Dispatch().RegistryAnnouncement.Notify(ctx)
	}

	return true
}

func (r *Registry) Save() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.save()
}

func (r *Registry) save() bool {
	data, err := yaml.Marshal(r)
	if err != nil {
		witness.Error(
			error.Malformed,
			error.Registry,
			"unable to serialize registry",
			out.Pair("err", err.Error()))
		return false
	}

	err = os.WriteFile(r.path, data, 0600) // only readable/writable by the spore
	if err != nil {
		witness.Error(
			error.Generic,
			error.Registry, 
			"unable to write registry",
			out.Pair("err", err.Error()))
		return false
	}

	return true
}

// node installation
// node uninstallation
func (r *Registry) OnNodeInstallation(ctx node_event.INodeInstallationContext) {
	man := ctx.Manifest()
	var checksum string
	if man.Trust != manifest.Developer {
		binary := man.GetBinaryPath()
		localChecksum, err := file.CalculateChecksum(binary)
		if err != nil {
			if man.Namespace != manifest.Hyphae || !os.IsPermission(err) {
				witness.Error(error.RuntimeFailure, error.Registry, "unable to checksum application", out.Pair("path", binary), out.Pair("err", err.Error()))
				return
			}
			var ok bool
			checksum, ok = hyphae.FileHash(binary)
			if !ok {
				witness.Error(error.RuntimeFailure, error.Registry, "unable to checksum application through Hyphae", out.Pair("path", binary))
				return
			}
		} else {
			checksum = localChecksum
		}
	}
	el := reg_el.ElementFromManifest(man, checksum)

	r.mu.Lock()
	defer r.mu.Unlock()

	r.Elements = append(r.Elements, el)
	if !r.save() {
		r.Elements = r.Elements[:len(r.Elements)-1]
		witness.Error(error.RuntimeFailure, error.Registry, "save failed")
		return
	}

	announcement := registry_event.New(el)
	event.Dispatch().RegistryAnnouncement.Notify(announcement)
	ctx.SetInstalled()
	witness.Spore("node installed", out.Pair("node", el.ID))
}

func (r *Registry) OnNodeUninstallation(node string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, el := range r.Elements {
		if node != el.ID {
			continue
		}

		previous := r.Elements
		r.Elements = append(append([]*reg_el.Element(nil), previous[:i]...), previous[i+1:]...)
		if !r.save() {
			r.Elements = previous
			witness.Error(error.RuntimeFailure, error.Registry, "uninstallation save failed", out.Pair("node", node))
			return
		}

		ctx := registry_event.New(el)
		event.Dispatch().RegistryWithdrawal.Notify(ctx)

		witness.Spore("node uninstalled", out.Pair("node", node))
		return
	}

	witness.Error(
		error.Missing,
		error.Registry,
		"element not found",
		out.Pair("node", node))
}