package rewriter

import (
	"net/http"
	"strconv"

	"github.com/bushev/gateway/internal/resolver"
)

type HeaderRewriter interface {
	Rewrite(r *http.Request, target *resolver.Target) error
}

type Rewriter struct{}

func (rw *Rewriter) Rewrite(r *http.Request, target *resolver.Target) error {
	r.Header.Set("X-User-ID", strconv.Itoa(target.UserID))
	r.Header.Set("X-Forwarded-Host", r.Host)
	r.Header.Set("X-CS-Real-Domain", "codesnack-ide.com")

	return nil
}
