package idempotency

import (
	"context"
	"net/http"
)

type contextKey struct{}

// WithKey returns a context carrying the idempotency key.
func WithKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, contextKey{}, key)
}

// Transport wraps an http.RoundTripper and adds Idempotency-Key header
// when the context carries a key set via WithKey.
type Transport struct {
	Inner http.RoundTripper
}

func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if key, ok := req.Context().Value(contextKey{}).(string); ok && key != "" {
		req = req.Clone(req.Context())
		req.Header.Set("Idempotency-Key", key)
	}
	inner := t.Inner
	if inner == nil {
		inner = http.DefaultTransport
	}
	return inner.RoundTrip(req)
}
