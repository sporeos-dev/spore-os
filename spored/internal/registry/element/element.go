// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package reg_el

type imanifest interface {
	GetId() string
	GetName() string
	GetTrust() string
	GetManifestPath() string
	GetManifestChecksum() string
	GetBinaryPath() string
}

type Element struct {
	ID             string `yaml:"id"`
	Name           string `yaml:"name"`
	Manifest       string `yaml:"manifest"`
	Checksum       string `yaml:"checksum"`
	Binary         string `yaml:"binary"`
	BinaryChecksum string `yaml:"binaryChecksum"`
}

func ElementFromManifest(man imanifest, binaryChecksum string) *Element {
	el := &Element{
		ID:             man.GetId(),
		Name:           man.GetName(),
		Manifest:       man.GetManifestPath(),
		Checksum:       man.GetManifestChecksum(),
		Binary:         man.GetBinaryPath(),
		BinaryChecksum: binaryChecksum,
	}

	if man.GetTrust() == "developer" {
		el.Checksum = "developer"
		el.BinaryChecksum = "developer"
	}

	return el
}
