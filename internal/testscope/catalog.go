// Package testscope describes business ownership independent of execution profiles.
package testscope

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
)

//go:embed catalog.json
var data []byte

//go:embed pending.json
var pending []byte

//go:embed special.json
var special []byte

type Module struct {
	ID     string   `json:"id"`
	Domain string   `json:"domain"`
	Name   string   `json:"name"`
	Cases  []string `json:"cases"`
}
type Route struct {
	CTOMode                      string `json:"cto_mode,omitempty"`
	Config, Suite, Profile, Case string
	Smoke, Sample, Isolated      bool
	Quick                        int
}
type ExcludedRoute struct{ Case, Profile, Source, Reason string }

type Entry struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Module string `json:"module,omitempty"`
	Status string `json:"status"`
	Scope  string `json:"scope"`
}
type Catalog struct {
	Aliases          map[string]string
	Modules          []Module
	Selections       []Route
	Excluded         []ExcludedRoute
	Pending, Special []Entry
}

func Load() (Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	if err := json.Unmarshal(pending, &c.Pending); err != nil {
		return c, err
	}
	return c, json.Unmarshal(special, &c.Special)
}

// Keep business ownership out of the execution contract and case digest.
var owners = sync.OnceValue(func() map[string]Module {
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		panic(err)
	}
	result := make(map[string]Module)
	for _, m := range c.Modules {
		for _, id := range m.Cases {
			result[id] = m
		}
	}
	return result
})

func Ownership(id string) (string, string) {
	m := owners()[id]
	return m.Domain, m.ID
}

func (c Catalog) Select(domains, modules []string) ([]Module, error) {
	chosen := map[string]bool{}
	for _, domain := range domains {
		name := domain
		if v, ok := c.Aliases[domain]; ok {
			name = v
		}
		found := false
		for _, m := range c.Modules {
			if name == m.Domain {
				chosen[m.ID] = true
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown domain %q", domain)
		}
	}
	for _, id := range modules {
		for _, entry := range c.Pending {
			if id == entry.ID {
				return nil, fmt.Errorf("%s 为预留入口，尚无独立用例", entry.Name)
			}
		}
		if !slices.ContainsFunc(c.Modules, func(m Module) bool { return m.ID == id }) {
			return nil, fmt.Errorf("unknown module %q", id)
		}
		chosen[id] = true
	}
	var result []Module
	for _, m := range c.Modules {
		if len(chosen) == 0 || chosen[m.ID] {
			result = append(result, m)
		}
	}
	return result, nil
}
