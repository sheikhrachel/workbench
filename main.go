package main

/*
Copyright 2023-2025 Rachel Sheikh

	Permission is hereby granted, free of charge, to any person obtaining a copy of
	this software and associated documentation files (the “Software”), to deal in the
	Software without restriction, including without limitation the rights to use,
	copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the
	Software, and to permit persons to whom the Software is furnished to do so,
	subject to the following conditions:

	The above copyright notice and this permission notice shall be included in
	all copies or substantial portions of the Software.

	THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED,
	INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A
	PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT
	HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
	OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
	SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
*/
import (
	"cmp"
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sheikhrachel/workbench/api_common/call"
	"github.com/sheikhrachel/workbench/api_common/router"
	"github.com/sheikhrachel/workbench/handlers"
)

//go:embed swaggerui
var swaggerUI embed.FS

func main() {
	if err := run(); err != nil {
		slog.Error("workbench stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cc := call.New(cmp.Or(os.Getenv("ENV"), "local"), cmp.Or(os.Getenv("REGION"), "us-west-2"))
	server := &http.Server{
		Addr:              ":8080",
		Handler:           newHandler(handlers.New(cc)),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}

	if key := os.Getenv("WEATHER_API_KEY"); key != "" {
		temp, err := getWeather(ctx, http.DefaultClient, key)
		if err != nil {
			slog.Warn("Seattle weather unavailable", "error", err)
		} else {
			slog.Info("Seattle weather", "temp_f", temp)
		}
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("starting workbench", "addr", server.Addr, "env", cc.Env)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func newHandler(h *handlers.Handler) http.Handler {
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	assets, err := fs.Sub(swaggerUI, "swaggerui")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /swagger", http.RedirectHandler("/swagger/", http.StatusMovedPermanently))
	mux.Handle("GET /swagger/", http.StripPrefix("/swagger", http.FileServerFS(assets)))
	return router.WithMiddleware(mux)
}
