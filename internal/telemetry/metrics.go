package telemetry

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	accepted  atomic.Uint64
	rejected  atomic.Uint64
	active    atomic.Int64
	completed atomic.Uint64
}

func (m *Metrics) Accepted() {
	m.accepted.Add(1)
	m.active.Add(1)
}

func (m *Metrics) Rejected() {
	m.rejected.Add(1)
}

func (m *Metrics) Completed() {
	m.completed.Add(1)
	m.active.Add(-1)
}

func (m *Metrics) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w,
			"# HELP wisdom_tcp_connections_accepted_total Accepted TCP connections.\n"+
				"# TYPE wisdom_tcp_connections_accepted_total counter\n"+
				"wisdom_tcp_connections_accepted_total %d\n"+
				"# HELP wisdom_tcp_connections_rejected_total Connections rejected by limits.\n"+
				"# TYPE wisdom_tcp_connections_rejected_total counter\n"+
				"wisdom_tcp_connections_rejected_total %d\n"+
				"# HELP wisdom_tcp_connections_active Current active TCP connections.\n"+
				"# TYPE wisdom_tcp_connections_active gauge\n"+
				"wisdom_tcp_connections_active %d\n"+
				"# HELP wisdom_tcp_connections_completed_total Completed TCP connections.\n"+
				"# TYPE wisdom_tcp_connections_completed_total counter\n"+
				"wisdom_tcp_connections_completed_total %d\n",
			m.accepted.Load(),
			m.rejected.Load(),
			m.active.Load(),
			m.completed.Load(),
		)
	})
	return mux
}
