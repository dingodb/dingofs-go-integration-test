package config

import (
	"fmt"
	"slices"
	"sort"

	"dingofs-test/internal/cases"
	"go.yaml.in/yaml/v3"
)

// Filters select ordinary cases. Maintenance, fault and nightly workloads
// require an explicit case ID so catalog growth cannot enable them implicitly.
func suiteCaseList(suite *yaml.Node) (*yaml.Node, error) {
	ids := mappingValue(suite, "cases")
	categories, tags := mappingValue(suite, "categories"), mappingValue(suite, "tags")
	if categories == nil && tags == nil {
		return ids, nil
	}
	if ids != nil {
		return nil, fmt.Errorf("choose explicit cases or catalog filters")
	}
	values := func(node *yaml.Node) ([]string, error) {
		if node == nil {
			return nil, nil
		}
		if node.Kind != yaml.SequenceNode || len(node.Content) == 0 {
			return nil, fmt.Errorf("catalog filters require nonempty lists")
		}
		var out []string
		for _, v := range node.Content {
			if v.ShortTag() != "!!str" || v.Value == "" || slices.Contains(out, v.Value) {
				return nil, fmt.Errorf("invalid or duplicate catalog filter %q", v.Value)
			}
			out = append(out, v.Value)
		}
		return out, nil
	}
	cats, err := values(categories)
	if err != nil {
		return nil, err
	}
	ts, err := values(tags)
	if err != nil {
		return nil, err
	}
	var names []string
	knownCats, knownTags := map[string]bool{}, map[string]bool{}
	for _, c := range cases.Catalog() {
		d := c.Definition
		knownCats[d.Category] = true
		caseTags := cases.QueryTags(d)
		for _, tag := range caseTags {
			knownTags[tag] = true
		}
		if d.RunLevel == "nightly" || c.Execution.JointMode != "" || slices.ContainsFunc(c.Execution.Capabilities, func(cap string) bool { return cap != "cache.observe" }) {
			continue
		}
		if len(cats) > 0 && !slices.Contains(cats, d.Category) {
			continue
		}
		if len(ts) > 0 && !slices.ContainsFunc(ts, func(tag string) bool { return slices.Contains(caseTags, tag) }) {
			continue
		}
		names = append(names, c.ID)
	}
	for _, cat := range cats {
		if !knownCats[cat] {
			return nil, fmt.Errorf("unknown category %q", cat)
		}
	}
	for _, tag := range ts {
		if !knownTags[tag] {
			return nil, fmt.Errorf("unknown tag %q", tag)
		}
	}
	sort.Strings(names)
	list := &yaml.Node{Kind: yaml.SequenceNode}
	for _, id := range names {
		list.Content = append(list.Content, stringNode(id))
	}
	return list, nil
}
