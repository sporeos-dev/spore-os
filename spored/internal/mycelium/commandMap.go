package mycelium

import (
	"slices"
	"spored/internal/base"
	manifest_event "spored/internal/event/manifest"
	"spored/internal/utilities/error"
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"strings"
	"sync"
)

type commandMap struct {
	*base.Base
	mu            sync.RWMutex
	commands      map[string]string   // cmd -> node
	abbreviations map[string][]string // [abbr] -> cmd; multiple implies collision
	inputs        map[string]map[string]struct{}
}

func newCommandMap() *commandMap {
	return &commandMap{
		Base:          base.New().Set("mycelium", "command-map"),
		commands:      make(map[string]string),
		abbreviations: make(map[string][]string),
		inputs:        make(map[string]map[string]struct{}),
	}
}

func (c *commandMap) retrieveInputs(cmd string) (map[string]struct{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	candidates := c.abbreviations[cmd]
	if len(candidates) != 1 {
		witness.Error(error.Missing, error.Mycelium, "command not uniquely resolved", out.Pair("command", cmd))
		return nil, false
	}
	inputs, ok := c.inputs[candidates[0]]
	if !ok {
		witness.Error(error.Missing, error.Mycelium, "command inputs not found", out.Pair("command", cmd))
		return nil, false
	}
	return inputs, true
}

func (c *commandMap) mapCommand(cmd, node string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.commands[cmd] = node
}

// nodeid, fqname, ok
func (c *commandMap) retrieveNodeAndFqName(cmd string) (string, string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	arr, ok := c.abbreviations[cmd]
	if !ok || len(arr) == 0 {
		witness.Error(error.Missing, error.Mycelium, "command not found")
		return "", "", false
	} else if len(arr) > 1 {
		witness.Error(error.Collision, error.Mycelium, "command collision", out.Pair("command", cmd))
		return "", "", false
	}

	node, ok := c.commands[arr[0]]
	if !ok {
		witness.Error(error.Missing, error.Mycelium, "command not found")
		return "", "", false
	}
	return node, arr[0], true
}

// manifest announcement
func (c *commandMap) OnManifestAnnouncement(ctx manifest_event.IManifestAnnouncementContext) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if slices.Contains(ctx.Manifest().Roles, "raw") {
		c.register(ctx.Manifest().ID, ctx.Manifest().ID, nil)
	}
	for _, cmd := range ctx.Manifest().Api {
		if cmd.Name == "hint" && slices.Contains(ctx.Manifest().Roles, "hint") {
			continue
		}
		fqName := ctx.Manifest().ID + "." + cmd.Name
		inputs := make(map[string]struct{})
		if cmd.Inputs != nil {
			for _, input := range *cmd.Inputs {
				inputs[input.Name] = struct{}{}
			}
		}
		c.register(fqName, ctx.Manifest().ID, inputs)
	}
}

// manifest withdrawal
func (c *commandMap) OnManifestWithdrawal(ctx manifest_event.IManifestWithdrawalContext) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if slices.Contains(ctx.Manifest().Roles, "raw") {
		c.withdraw(ctx.Manifest().ID, ctx.Manifest().ID)
	}
	for _, cmd := range ctx.Manifest().Api {
		fqName := ctx.Manifest().ID + "." + cmd.Name
		c.withdraw(fqName, ctx.Manifest().ID)
	}
}

//
//
// private
// helpers
//

func (c *commandMap) register(name, node string, inputs map[string]struct{}) {
	for _, abbr := range commandAbbreviations(name) {
		if !slices.Contains(c.abbreviations[abbr], name) {
			c.abbreviations[abbr] = append(c.abbreviations[abbr], name)
		}
	}
	c.commands[name] = node
	c.inputs[name] = inputs
}

func (c *commandMap) withdraw(name, node string) {
	if c.commands[name] != node {
		return
	}
	delete(c.commands, name)
	delete(c.inputs, name)
	for _, abbr := range commandAbbreviations(name) {
		remaining := slices.DeleteFunc(c.abbreviations[abbr], func(candidate string) bool {
			return candidate == name
		})
		if len(remaining) == 0 {
			delete(c.abbreviations, abbr)
		} else {
			c.abbreviations[abbr] = remaining
		}
	}
}

func commandAbbreviations(fqName string) []string {
	parts := strings.Split(fqName, ".")
	abbreviations := make([]string, 0, len(parts))
	for i := len(parts) - 1; i >= 0; i-- {
		abbreviations = append(abbreviations, strings.Join(parts[i:], "."))
	}
	return abbreviations
}
