package tcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/middleman1337/mystro-container/logging"
)

// ApiServer is the small interface the operator uses to open a link to an
// agent.
type ApiServer struct {
	manager *PeerManager
	server  *http.Server
}

// InitializeApi prepares the interface of the peers.
func InitializeApi(manager *PeerManager) *ApiServer {
	api := &ApiServer{manager: manager}
	mux := http.NewServeMux()
	mux.HandleFunc("/peers", api.handlePeers)
	mux.HandleFunc("/peers/", api.handlePeer)
	api.server = &http.Server{
		Addr:              fmt.Sprintf("%s:%d", manager.instance.BindIP, manager.instance.Port),
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return api
}

// ListenAndServe serves the interface of the peers.
func (a *ApiServer) ListenAndServe() error {
	logging.LogInfo("starting the interface of the peers", "address", a.server.Addr)
	return a.server.ListenAndServe()
}

// handlePeers lists the peers or adds one.
func (a *ApiServer) handlePeers(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, http.StatusOK, map[string]interface{}{"peers": a.manager.Peers()})
	case http.MethodPost:
		target := TargetConfig{}
		if err := json.NewDecoder(request.Body).Decode(&target); err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := a.manager.AddPeer(ctx, target); err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
			return
		}
		writeJSON(writer, http.StatusOK, map[string]interface{}{"name": target.Name})
	default:
		writeJSON(writer, http.StatusMethodNotAllowed, map[string]interface{}{"error": "the method is not allowed"})
	}
}

// handlePeer shows one peer or takes it away.
func (a *ApiServer) handlePeer(writer http.ResponseWriter, request *http.Request) {
	name := strings.TrimPrefix(request.URL.Path, "/peers/")
	if name == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]interface{}{"error": "the peer names no target"})
		return
	}
	switch request.Method {
	case http.MethodDelete:
		if err := a.manager.RemovePeer(name); err != nil {
			writeJSON(writer, http.StatusNotFound, map[string]interface{}{"error": err.Error()})
			return
		}
		writeJSON(writer, http.StatusOK, map[string]interface{}{"name": name})
	default:
		writeJSON(writer, http.StatusMethodNotAllowed, map[string]interface{}{"error": "the method is not allowed"})
	}
}

// writeJSON writes the answer of the interface.
func writeJSON(writer http.ResponseWriter, status int, body map[string]interface{}) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	encoded, err := json.Marshal(body)
	if err != nil {
		return
	}
	_, _ = writer.Write(encoded)
}
