/*
Copyright paskal.maksim@gmail.com
Licensed under the Apache License, Version 2.0 (the "License")
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package web

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/maksim-paskal/k8s-supervisord/pkg/fatality"
	"github.com/maksim-paskal/k8s-supervisord/pkg/manager"
)

const httpTimeout = 10 * time.Second

func NewInstance() *Instance {
	return &Instance{
		Address: ":8080",
	}
}

type Instance struct {
	Disabled bool
	Address  string

	threads []*manager.Thread
}

func (i *Instance) SetThreads(threads []*manager.Thread) {
	i.threads = threads
}

func (i *Instance) ready(w http.ResponseWriter, r *http.Request) {
	threadsNotReady := 0

	for _, thread := range i.threads {
		if !thread.Ready() {
			threadsNotReady++
		}
	}

	if threadsNotReady > 0 {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("Not ready"))
	} else {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Ready"))
	}
}

func (i *Instance) healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func (i *Instance) Start(ctx context.Context) {
	if i.Disabled {
		slog.Info("Web server is disabled")
		return
	}
	slog.Info("Starting web server", "address", i.Address)

	mux := http.NewServeMux()
	mux.HandleFunc("/ready", i.ready)
	mux.HandleFunc("/healthz", i.healthz)

	server := &http.Server{
		Addr:    i.Address,
		Handler: mux,

		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},

		ReadTimeout:  httpTimeout,
		WriteTimeout: httpTimeout,
	}

	if err := server.ListenAndServe(); err != nil {
		fatality.Message("Failed to start web server", "error", err.Error())
	}
}
