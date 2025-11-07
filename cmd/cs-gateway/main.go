package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/bushev/gateway/internal"
	"github.com/bushev/gateway/internal/metrics_tracker"
	"github.com/bushev/gateway/internal/resolver"
	"github.com/bushev/gateway/internal/rewriter"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	fmt.Printf("Gateway\n")
	fmt.Printf("Version:    %s\n", version)
	fmt.Printf("Build Time: %s\n", buildTime)

	csResolver := &resolver.Resolver{}
	csRewriter := &rewriter.Rewriter{}
	csMetrics := &metrics_tracker.Metrics{}

	gw := gateway.New(csResolver, csRewriter, csMetrics)

	log.Println("Starting Gateway on :8080")
	err := http.ListenAndServe(":8080", gw)
	if err != nil {
		panic(err)
	}
}
