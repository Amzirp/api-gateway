package middleware

import (
	"net/http"
	"sync"
	"time"
)

type slidingWindow struct {
	mu       sync.Mutex
	requests []time.Time
	limit    int
	window   time.Duration
}

func newSlidingWindow(limit int, window time.Duration) *slidingWindow {
	return &slidingWindow{limit: limit, window: window}
}

func (sw *slidingWindow) allow() bool {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-sw.window)

	var valid []time.Time
	for _, t := range sw.requests {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	sw.requests = valid

	if len(sw.requests) >= sw.limit {
		return false
	}
	sw.requests = append(sw.requests, now)
	return true
}

type ipWindows struct {
	mu      sync.Mutex
	windows map[string]*slidingWindow
	limit   int
	window  time.Duration
}

func newIPWindows(limit int, window time.Duration) *ipWindows {
	return &ipWindows{
		windows: make(map[string]*slidingWindow),
		limit:   limit,
		window:  window,
	}
}

func (iw *ipWindows) get(ip string) *slidingWindow {
	iw.mu.Lock()
	defer iw.mu.Unlock()
	if w, ok := iw.windows[ip]; ok {
		return w
	}
	w := newSlidingWindow(iw.limit, iw.window)
	iw.windows[ip] = w
	return w
}

func RateLimit(limit int, window time.Duration) func(http.Handler) http.Handler {
	iw := newIPWindows(limit, window)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := realIP(r)
			if !iw.get(ip).allow() {
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func realIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	return r.RemoteAddr
}
