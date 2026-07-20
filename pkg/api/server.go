package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/TuranAbdulkadir/Astraea-Distributed-Cloud-OS/pkg/scheduler"
)

type APIServer struct {
	scheduler *scheduler.Scheduler
}

func NewAPIServer(sched *scheduler.Scheduler) *APIServer {
	return &APIServer{scheduler: sched}
}

func (s *APIServer) handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var pod scheduler.Pod
	if err := json.NewDecoder(r.Body).Decode(&pod); err != nil {
		http.Error(w, "Invalid Pod JSON", http.StatusBadRequest)
		return
	}

	node, err := s.scheduler.Schedule(&pod)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Successfully scheduled Pod '%s' to Node '%s'\n", pod.ID, node.ID)
}

func (s *APIServer) Start(port string) error {
	http.HandleFunc("/deploy", s.handleDeploy)
	fmt.Printf("[API Server] Listening on port %s...\n", port)
	return http.ListenAndServe(port, nil)
}
