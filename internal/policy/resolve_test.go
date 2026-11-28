package policy

import (
	"encoding/json"
	"strings"
	"testing"
)

func resolved(t *testing.T, raw string) *Resolved {
	t.Helper()
	var r Resolved
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	return &r
}

// Responses below are taken from OpenSearch 3.10.1.
func TestCheckResolved(t *testing.T) {
	p := New([]string{"allowed-*"})

	tests := []struct {
		name    string
		raw     string
		wantErr string
	}{
		{
			name: "allowed index",
			raw:  `{"indices":[{"name":"allowed-1","aliases":["allowed-ok"],"attributes":["open"]}],"aliases":[],"data_streams":[]}`,
		},
		{
			name: "alias to allowed index",
			raw:  `{"indices":[],"aliases":[{"name":"allowed-ok","indices":["allowed-1"]}],"data_streams":[]}`,
		},
		{
			name:    "alias to secret index",
			raw:     `{"indices":[],"aliases":[{"name":"allowed-alias","indices":["secret-1"]}],"data_streams":[]}`,
			wantErr: `via alias "allowed-alias" to index "secret-1"`,
		},
		{
			name: "wildcard matching an alias to a secret index",
			raw: `{"indices":[{"name":"allowed-1","aliases":["allowed-ok"],"attributes":["open"]}],
				"aliases":[{"name":"allowed-alias","indices":["secret-1"]},{"name":"allowed-ok","indices":["allowed-1"]}],
				"data_streams":[]}`,
			wantErr: `"secret-1"`,
		},
		{
			name: "allowed data stream with hidden backing indices",
			raw:  `{"indices":[],"aliases":[],"data_streams":[{"name":"allowed-ds","backing_indices":[".ds-allowed-ds-000001"],"timestamp_field":"@timestamp"}]}`,
		},
		{
			name:    "data stream outside allowlist",
			raw:     `{"indices":[],"aliases":[],"data_streams":[{"name":"secret-ds","backing_indices":[".ds-secret-ds-000001"]}]}`,
			wantErr: `data stream "secret-ds"`,
		},
		{
			name: "nothing matched",
			raw:  `{"indices":[],"aliases":[],"data_streams":[]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := p.CheckResolved("expr", resolved(t, tt.raw))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want it to contain %s", err, tt.wantErr)
			}
		})
	}
}

func TestCheckResolvedUnrestricted(t *testing.T) {
	r := resolved(t, `{"aliases":[{"name":"a","indices":["secret"]}]}`)
	if err := New(nil).CheckResolved("a", r); err != nil {
		t.Errorf("unrestricted policy rejected %v", err)
	}
}
