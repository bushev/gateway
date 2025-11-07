package gateway

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/bushev/gateway/internal/metrics_tracker"
	"github.com/bushev/gateway/internal/resolver"
	"github.com/bushev/gateway/internal/rewriter"
)

type Gateway struct {
	resolver resolver.TargetResolver
	rewriter rewriter.HeaderRewriter
	metrics  metrics_tracker.MetricsTracker
}

func New(resolver resolver.TargetResolver, rewriter rewriter.HeaderRewriter, metrics metrics_tracker.MetricsTracker) *Gateway {
	return &Gateway{
		resolver: resolver,
		rewriter: rewriter,
		metrics:  metrics,
	}
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	target, err := g.resolver.Resolve(ctx, r)
	if err != nil {
		log.Printf("Failed to resolve target: %v", err)
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	log.Printf("Proxying %s -> %s (user: %d)", r.Host, target.Host, target.UserID)

	if err := g.rewriter.Rewrite(r, target); err != nil {
		log.Printf("Failed to rewrite headers: %v", err)
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		return
	}

	targetURL, _ := url.Parse("http://" + target.Host)
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.ServeHTTP(w, r)

	g.metrics.Track(r.URL.Path, target.UserID)
}
