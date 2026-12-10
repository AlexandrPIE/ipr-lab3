package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {

	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "server"
	}

	slog.Info("[server]: creating new server multiplexer...")

	muxer := New(serviceName)

	slog.Warn("[server]: not ready yet, getting to some stuff")

	time.Sleep(5 * time.Second)

	slog.Info("[server]: listening :8080")
	if err := http.ListenAndServe(":8080", muxer.mux); err != nil {
		slog.Error("[server]: failed to listen :8080")
		panic(err)
	}
}

type Muxer struct {
	mux         *http.ServeMux
	ServiceName string
}

func New(serviceName string) *Muxer {
	muxer := &Muxer{
		mux:         http.NewServeMux(),
		ServiceName: serviceName,
	}

	muxer.mux.HandleFunc("/", muxer.IndexHandleFunc)
	muxer.mux.HandleFunc("/health", muxer.HealthHandleFunc)

	return muxer
}

func (m *Muxer) IndexHandleFunc(w http.ResponseWriter, r *http.Request) {

	helloString := fmt.Sprintf("Hello from %s", m.ServiceName)

	w.Write([]byte(helloString))
}

func (m *Muxer) HealthHandleFunc(w http.ResponseWriter, r *http.Request) {

	slog.Info("[server]: get request", "METHOD", r.Method, "URI", r.RequestURI, "IP", r.RemoteAddr)

	switch r.Method {
	case http.MethodGet:
		w.Write([]byte("OK"))
	default:
		w.WriteHeader(405)
		w.Write([]byte("cannot handle request"))
	}

}
