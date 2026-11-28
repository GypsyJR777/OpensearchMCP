package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/GypsyJR777/OpensearchMCP/internal/opensearch"
	"github.com/GypsyJR777/OpensearchMCP/internal/policy"
)

// indexExpression checks an index expression against the allowlist, including
// whatever it resolves to through aliases, and returns it normalized.
func (d *Deps) indexExpression(ctx context.Context, expr string) (string, error) {
	expr, err := d.Policy.Expression(expr)
	if err != nil {
		return "", err
	}
	return expr, d.checkResolved(ctx, expr)
}

// concreteIndex is indexExpression for tools that need a single name.
func (d *Deps) concreteIndex(ctx context.Context, index string) (string, error) {
	index, err := d.Policy.Concrete(index)
	if err != nil {
		return "", err
	}
	return index, d.checkResolved(ctx, index)
}

// checkResolved asks OpenSearch what expr expands to. It costs one extra
// request, so it runs only when an allowlist is configured, and it fails
// closed: if resolution fails, the call is denied.
func (d *Deps) checkResolved(ctx context.Context, expr string) error {
	if !d.Policy.Restricted() {
		return nil
	}
	raw, err := d.Backend.Do(ctx, opensearch.Request{
		Method: http.MethodGet,
		Path:   "/_resolve/index/" + expr,
		// Wider than the default "open" on purpose: a hidden alias that a
		// request could still reach must not escape the check.
		Query: url.Values{"expand_wildcards": {"all"}},
	})
	if err != nil {
		return fmt.Errorf("checking OPENSEARCH_ALLOWED_INDICES: resolving %q failed: %w", expr, err)
	}
	var r policy.Resolved
	if err := json.Unmarshal(raw, &r); err != nil {
		return fmt.Errorf("checking OPENSEARCH_ALLOWED_INDICES: decoding _resolve response: %w", err)
	}
	return d.Policy.CheckResolved(expr, &r)
}
