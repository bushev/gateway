package resolver

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
)

type TargetResolver interface {
	Resolve(ctx context.Context, r *http.Request) (*Target, error)
}

type Resolver struct{}

func (r *Resolver) Resolve(ctx context.Context, req *http.Request) (*Target, error) {
	host := req.Host

	re := regexp.MustCompile(`^u(?P<user>\d+)-(?P<port>\d+)\.`)
	matches := re.FindStringSubmatch(host)

	if matches == nil {
		return nil, fmt.Errorf("invalid host pattern: %s", host)
	}

	userID, _ := strconv.Atoi(matches[1])
	port := matches[2]

	targetIP := r.getContainerIP(userID)

	return &Target{
		Host:   fmt.Sprintf("%s:%s", targetIP, port),
		UserID: userID,
	}, nil
}

func (r *Resolver) getContainerIP(userID int) string {
	// TODO: Make DB lookup with LRU caching

	return "192.168.1.100"
}
