package metrics

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/pipeline"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/transport"
)

type Registry struct {
	Collected atomic.Int64
	Published atomic.Int64
	Failures  atomic.Int64
}

func NewServer(address string, registry *Registry, store *pipeline.AggregateStore) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = fmt.Fprintf(w, "climate_collected_total %d\n", registry.Collected.Load())
		_, _ = fmt.Fprintf(w, "climate_published_total %d\n", registry.Published.Load())
		_, _ = fmt.Fprintf(w, "climate_failures_total %d\n", registry.Failures.Load())
	})
	mux.HandleFunc("/arrow", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.apache.arrow.stream")
		var buffer bytes.Buffer
		if err := transport.WriteArrowStream(&buffer, store.Snapshot()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeContent(w, nil, "climate_windows.arrow", time.Now().UTC(), bytes.NewReader(buffer.Bytes()))
	})
	return &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
}

func Shutdown(ctx context.Context, server *http.Server) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return server.Shutdown(timeoutCtx)
}
