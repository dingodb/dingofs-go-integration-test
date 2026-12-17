package report

import "dingofs-test/internal/testscope"

// Older reports may predate the per-case ownership snapshot. Use the same
// registry as the CLI for navigation, leaving unregistered IDs unclassified.
type portalDomain struct {
	Name    string
	Cases   []string
	Modules map[string]string
}

func portalDomains() []portalDomain {
	catalog, err := testscope.Load()
	if err != nil {
		return nil
	}
	var domains []portalDomain
	indices := make(map[string]int)
	for _, m := range catalog.Modules {
		i, ok := indices[m.Domain]
		if !ok {
			i = len(domains)
			indices[m.Domain] = i
			domains = append(domains, portalDomain{Name: m.Domain, Modules: map[string]string{}})
		}
		d := &domains[i]
		d.Cases = append(d.Cases, m.Cases...)
		for _, id := range m.Cases {
			d.Modules[id] = m.ID
		}
	}
	return domains
}
