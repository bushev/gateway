package gateway

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bushev/gateway/internal"
	"github.com/bushev/gateway/internal/resolver"
)

type mockResolver struct {
	target *resolver.Target
	err    error
}

func (m *mockResolver) Resolve(ctx context.Context, r *http.Request) (*resolver.Target, error) {
	return m.target, m.err
}

type mockRewriter struct{}

func (m *mockRewriter) Rewrite(r *http.Request, target *resolver.Target) error {
	return nil
}

type mockMetrics struct{}

func (m *mockMetrics) Track(url string, userID int) {
	fmt.Printf("Tracking %s %d\n", url, userID)
}

func TestGateway(t *testing.T) {
	csResolver := &mockResolver{
		target: &resolver.Target{
			Host:   "example.com:80",
			UserID: 777,
		},
	}

	gw := gateway.New(csResolver, &mockRewriter{}, &mockMetrics{})

	req := httptest.NewRequest("GET", "http://u123-8000.test.com/api/test", nil)
	rec := httptest.NewRecorder()

	gw.ServeHTTP(rec, req)

	if rec.Code == http.StatusNotFound {
		t.Error("Expected successful proxy")
	}
}
