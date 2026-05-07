package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

var reqChan chan LookUpStruct

type LookUpStruct struct {
	Token    string
	RespChan chan ResultStruct
}

type ResultStruct struct {
	URL      string
	NotFound bool
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.URL.Query().Get("q"))
	respChan := make(chan ResultStruct)
	reqChan <- LookUpStruct{
		Token: token,
		RespChan: respChan,
	}

	res := <- respChan
	if res.NotFound {
		http.Error(w, "Shortcut not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, res.URL, http.StatusTemporaryRedirect)
}

func startWatcher(wg *sync.WaitGroup, filename string) (chan LookUpStruct, chan struct{}) {
	reqChan := make(chan LookUpStruct, 10)
	stopChan := make(chan struct{}, 1)
	watcher := NewWatcher(filename, 5 * time.Minute, wg)

	wg.Add(1)
	go func() {
		defer wg.Done()
		var targets map[string]string
		for {
			select {
			case <-stopChan:
				close(watcher.stopC)
				return
			case newTargets := <-watcher.targetsC:
				if newTargets != nil {
					targets = newTargets
				}
			case req := <-reqChan:
				token := req.Token
				if url, ok := targets[token]; ok {
					req.RespChan <- ResultStruct{
						URL: url,
						NotFound: false,
					}
				} else {
					req.RespChan <- ResultStruct{
						NotFound: true,
					}
				}
			}
		}
	}()

	return reqChan, stopChan
}

func main() {
	var wg sync.WaitGroup
	var stopChan chan struct{}
	reqChan, stopChan = startWatcher(&wg, "data/list.txt")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", redirectHandler)

	port := 10000
	srv := &http.Server{
		Addr: fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	srvErr := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		slog.Info("Server starting", "port", port)
		srvErr <- srv.ListenAndServe()
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <- srvErr:
		slog.Error("Server failed to start", "error", err)
	case <- sigChan:
		slog.Info("Signal received, shutting down gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			slog.Error("Server forced to shutdown", "error", err)
		}
	}

	close(stopChan)
	wg.Wait()
	slog.Info("Server exited properly")
}
