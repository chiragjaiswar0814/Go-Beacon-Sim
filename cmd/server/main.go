package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"go-beacon-sim/internal/marshal"
)

type Server struct {
	beacons map[string]*BeaconState
	mu      sync.RWMutex
}

type BeaconState struct {
	LastSeen   time.Time
	CheckInCount int
	SystemInfo interface{}
}

func main() {
	port := flag.Int("port", 8443, "Server port")
	flag.Parse()

	server := &Server{
		beacons: make(map[string]*BeaconState),
	}

	http.HandleFunc("/beacon", server.HandleBeacon)
	http.HandleFunc("/status", server.HandleStatus)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("[+] Mock C2 server starting on %s", addr)
	log.Printf("[+] Endpoints:")
	log.Printf("    - POST /beacon  : Beacon check-in")
	log.Printf("    - GET  /status  : Server status")
	
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("[!] Server failed: %v", err)
	}
}

func (s *Server) HandleBeacon(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("[!] Failed to read request body: %v", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Parse check-in
	var checkIn marshal.CheckIn
	if err := json.Unmarshal(body, &checkIn); err != nil {
		log.Printf("[!] Failed to unmarshal check-in: %v", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	// Log check-in
	log.Printf("[+] Check-in from beacon: %s", checkIn.BeaconID)
	log.Printf("    Status: %s", checkIn.Status)
	if checkIn.SystemInfo != nil {
		log.Printf("    Hostname: %s", checkIn.SystemInfo.Hostname)
		log.Printf("    Username: %s", checkIn.SystemInfo.Username)
		log.Printf("    OS: %s/%s", checkIn.SystemInfo.OS, checkIn.SystemInfo.Arch)
	}
	
	if len(checkIn.TaskResults) > 0 {
		log.Printf("    Task results: %d", len(checkIn.TaskResults))
		for _, result := range checkIn.TaskResults {
			log.Printf("      - %s: %s (success: %t)", result.TaskID, result.Output, result.Success)
		}
	}

	// Update beacon state
	s.mu.Lock()
	state, exists := s.beacons[checkIn.BeaconID]
	if !exists {
		state = &BeaconState{}
		s.beacons[checkIn.BeaconID] = state
		log.Printf("[+] New beacon registered: %s", checkIn.BeaconID)
	}
	state.LastSeen = time.Now()
	state.CheckInCount++
	state.SystemInfo = checkIn.SystemInfo
	s.mu.Unlock()

	// Create response with sample commands
	response := marshal.Response{
		Commands: []marshal.Command{},
	}

	// Send a sample command every 5th check-in
	if state.CheckInCount%5 == 0 {
		response.Commands = append(response.Commands, marshal.Command{
			TaskID:      fmt.Sprintf("task-%d", time.Now().Unix()),
			Type:        "info",
			Instruction: "System information request",
		})
	}

	// Marshal response
	responseData, err := json.Marshal(response)
	if err != nil {
		log.Printf("[!] Failed to marshal response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(responseData)
}

func (s *Server) HandleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	status := struct {
		ActiveBeacons int                       `json:"active_beacons"`
		Beacons       map[string]*BeaconState   `json:"beacons"`
	}{
		ActiveBeacons: len(s.beacons),
		Beacons:       s.beacons,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
