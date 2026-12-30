// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package manifest

import "strings"

// reservedArgNames are protocol keywords that may not be used as input/output names.
var reservedArgNames = map[string]bool{
	"cast": true, "capture": true, "ok": true, "error": true, "cancelled": true,
	"code": true, "what": true,
}

// ValidateReservedLanguage returns an error string if the manifest violates any
// reserved-language rule: SPORE. ID prefix, reserved argument names, or reserved
// subject names ("witness", "publish").
func (m *Manifest) ValidateReservedLanguage() string {
	if strings.HasPrefix(m.ID, "SPORE.") {
		return "node id uses reserved SPORE. namespace: " + m.ID
	}
	if strings.Contains(m.ID, ":") {
		return "node id contains reserved colon: " + m.ID
	}
	for _, cmd := range m.Api {
		if strings.Contains(cmd.Name, ":") {
			return "subject name contains reserved colon: " + cmd.Name
		}
		if cmd.Name == "witness" || strings.HasPrefix(cmd.Name, "witness ") {
			return "subject name is reserved: " + cmd.Name
		}
		if cmd.Name == "publish" || strings.HasPrefix(cmd.Name, "publish ") {
			return "subject name is reserved: " + cmd.Name
		}
		if err := checkArgs(cmd.Inputs); err != "" {
			return err
		}
		if err := checkOutputs(cmd.Outputs); err != "" {
			return err
		}
	}
	for _, topic := range m.Topics {
		if strings.Contains(topic.Name, ":") {
			return "topic name contains reserved colon: " + topic.Name
		}
		if topic.Name == "witness" || strings.HasPrefix(topic.Name, "witness ") {
			return "topic name is reserved: " + topic.Name
		}
		if topic.Name == "publish" || strings.HasPrefix(topic.Name, "publish ") {
			return "topic name is reserved: " + topic.Name
		}
		if err := checkOutputs(topic.Outputs); err != "" {
			return err
		}
	}
	for _, watch := range m.Watches {
		if strings.Contains(watch.Name, ":") {
			return "watch name contains reserved colon: " + watch.Name
		}
		if err := checkArgs(watch.Inputs); err != "" {
			return err
		}
		if err := checkOutputs(watch.Outputs); err != "" {
			return err
		}
	}
	for _, target := range m.Guards {
		if !validQualifiedCapability(target) {
			return "invalid guarded capability: " + target
		}
	}
	for _, target := range m.Mutates {
		if !validQualifiedCapability(target) {
			return "invalid mutated capability: " + target
		}
	}
	return ""
}

func validQualifiedCapability(target string) bool {
	node, capability, ok := strings.Cut(target, ".")
	return ok && node != "" && capability != "" && !strings.ContainsAny(target, " \t\r\n\v\f:=~<>|\"'[]{}")
}

func checkArgs(inputs *[]Input) string {
	if inputs == nil {
		return ""
	}
	for _, in := range *inputs {
		if strings.HasPrefix(in.Name, "spore.") || reservedArgNames[in.Name] {
			return "reserved argument name in input: " + in.Name
		}
	}
	return ""
}

func checkOutputs(outputs *[]Output) string {
	if outputs == nil {
		return ""
	}
	for _, out := range *outputs {
		if strings.HasPrefix(out.Name, "spore.") || reservedArgNames[out.Name] {
			return "reserved argument name in output: " + out.Name
		}
	}
	return ""
}

func (m *Manifest) CommandIds() []string {
	ids := make([]string, 0, len(m.Api))
	for _, el := range m.Api {
		ids = append(ids, el.Name)
	}
	return ids
}

func (m *Manifest) TopicIds() []string {
	ids := make([]string, 0, len(m.Topics))
	for _, el := range m.Topics {
		ids = append(ids, el.Name)
	}
	return ids
}
