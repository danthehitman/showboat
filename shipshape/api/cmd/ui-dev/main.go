// ui-dev serves static files and proxies the Compose API over local HTTPS.
// It is development tooling, not the production hosting topology.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cert := flag.String("cert", "", "local certificate path")
	key := flag.String("key", "", "local private key path")
	webDir := flag.String("web", "", "static UI directory")
	flag.Parse()
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(logger, *cert, *key, *webDir); err != nil {
		logger.Error("local UI stopped", "error_type", fmt.Sprintf("%T", err))
		os.Exit(1)
	}
}

func run(logger *slog.Logger, cert, key, webDir string) error {
	if cert == "" || key == "" || webDir == "" {
		return fmt.Errorf("local UI requires certificate, key and static directory")
	}
	// Fixed Compose destination: never use host AWS credentials or route to a
	// real account. Preserve API paths, Origin and cookies without rewriting.
	upstream, _ := url.Parse("http://api:8080")
	proxy := httputil.NewSingleHostReverseProxy(upstream)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	proxy.Transport = transport
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.ErrorContext(r.Context(), "local API proxy failed", "error_type", fmt.Sprintf("%T", err))
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "API unavailable", http.StatusBadGateway)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", proxy)
	mux.Handle("/auth/", proxy)
	mux.Handle("/healthz", proxy)
	static := http.FileServer(http.Dir(webDir))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; object-src 'none'")
		static.ServeHTTP(w, r)
	}))
	server := &http.Server{
		// Container listener; Compose publishes it on host loopback only.
		Addr: ":8443", Handler: mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
		MaxHeaderBytes: 16 * 1024,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServeTLS(cert, key) }()
	logger.Warn("LOCAL DEVELOPMENT ONLY: HTTPS UI and API proxy listening")
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
