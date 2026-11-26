package trigger

import (
	"encoding/json"
	"log"
	"net/http"
)

type Server struct {
	port    string
	token   string
	collect func()
}

func New(port, token string, collect func()) *Server {
	return &Server{port: port, token: token, collect: collect}
}

func (s *Server) Start() {
	if s.port == "0" {
		log.Println("trigger server disabled (MONITOR_TRIGGER_PORT=0)")
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/trigger", s.handleTrigger)
	mux.HandleFunc("/health", s.handleHealth)

	log.Printf("trigger server listening on :%s", s.port)
	if err := http.ListenAndServe(":"+s.port, mux); err != nil {
		log.Printf("trigger server stopped: %v", err)
	}
}

func (s *Server) handleTrigger(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Authorization") != "Bearer "+s.token {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	go s.collect()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "collecting"})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
