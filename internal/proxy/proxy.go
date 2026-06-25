package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/user/api-gateway/internal/config"
	"github.com/user/api-gateway/internal/middleware"
)

type Gateway struct {
	routes  []routeEntry
	secret  string
}

type routeEntry struct {
	cfg     config.Route
	proxy   *httputil.ReverseProxy
	handler http.Handler
}

func New(cfg *config.Config) (*Gateway, error) {
	gw := &Gateway{secret: cfg.JWTSecret}

	for _, r := range cfg.Routes {
		target, err := url.Parse(r.Target)
		if err != nil {
			return nil, err
		}

		rp := httputil.NewSingleHostReverseProxy(target)
		rp.Transport = &http.Transport{
			ResponseHeaderTimeout: r.Timeout.Duration,
		}

		origDirector := rp.Director
		strip := r.StripPrefix
		path := r.Path
		rp.Director = func(req *http.Request) {
			origDirector(req)
			if strip {
				req.URL.Path = strings.TrimPrefix(req.URL.Path, path)
				if req.URL.Path == "" {
					req.URL.Path = "/"
				}
				req.URL.RawPath = req.URL.Path
			}
			req.Header.Set("X-Forwarded-Host", req.Host)
			req.Header.Del("X-Forwarded-For")
		}

		var h http.Handler = rp

		if r.RateLimit != nil {
			h = middleware.RateLimit(r.RateLimit.Requests, r.RateLimit.Window.Duration)(h)
		}
		if r.Auth {
			h = middleware.JWTAuth(cfg.JWTSecret)(h)
		}

		gw.routes = append(gw.routes, routeEntry{cfg: r, proxy: rp, handler: h})
	}

	return gw, nil
}

func (gw *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	for _, entry := range gw.routes {
		if !strings.HasPrefix(r.URL.Path, entry.cfg.Path) {
			continue
		}
		if len(entry.cfg.Methods) > 0 && !methodAllowed(r.Method, entry.cfg.Methods) {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		entry.handler.ServeHTTP(w, r)
		return
	}
	http.NotFound(w, r)
}

func methodAllowed(method string, allowed []string) bool {
	for _, m := range allowed {
		if strings.EqualFold(m, method) {
			return true
		}
	}
	return false
}

var _ = time.Second
