package policy

import "fmt"

// Resolved is the response of GET /_resolve/index/{expr}: everything an index
// expression expands to on the cluster.
type Resolved struct {
	Indices []struct {
		Name string `json:"name"`
	} `json:"indices"`
	Aliases []struct {
		Name    string   `json:"name"`
		Indices []string `json:"indices"`
	} `json:"aliases"`
	DataStreams []struct {
		Name           string   `json:"name"`
		BackingIndices []string `json:"backing_indices"`
	} `json:"data_streams"`
}

// CheckResolved verifies that everything expr resolved to is allowed.
//
// Expression only checks names, so an allowed name can still reach other
// indices through an alias: "allowed-alias" pointing to "secret", or "allowed-*"
// matching such an alias. Every index behind every alias must be allowed. The
// backing indices of an allowed data stream are allowed implicitly, since a
// data stream cannot point anywhere else.
func (p *Policy) CheckResolved(expr string, r *Resolved) error {
	if !p.Restricted() {
		return nil
	}

	backing := map[string]bool{}
	for _, ds := range r.DataStreams {
		if !p.AllowsName(ds.Name) {
			return fmt.Errorf("index expression %q resolves to data stream %q, which is not allowed by OPENSEARCH_ALLOWED_INDICES", expr, ds.Name)
		}
		for _, idx := range ds.BackingIndices {
			backing[idx] = true
		}
	}
	allowed := func(index string) bool { return backing[index] || p.AllowsName(index) }

	for _, idx := range r.Indices {
		if !allowed(idx.Name) {
			return fmt.Errorf("index expression %q resolves to index %q, which is not allowed by OPENSEARCH_ALLOWED_INDICES", expr, idx.Name)
		}
	}
	for _, alias := range r.Aliases {
		for _, idx := range alias.Indices {
			if !allowed(idx) {
				return fmt.Errorf("index expression %q resolves via alias %q to index %q, which is not allowed by OPENSEARCH_ALLOWED_INDICES", expr, alias.Name, idx)
			}
		}
	}
	return nil
}
