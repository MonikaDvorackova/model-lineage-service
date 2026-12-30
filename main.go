package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

type Node struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Parents []string `json:"parents"`
	Digest  string   `json:"digest"`
}

var mu sync.RWMutex
var nodes = map[string]Node{}

func reaches(from, target string, seen map[string]bool) bool {
	if from == target {
		return true
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	n, ok := nodes[from]
	if !ok {
		return false
	}
	for _, p := range n.Parents {
		if reaches(p, target, seen) {
			return true
		}
	}
	return false
}

func nodeHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/nodes/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	mu.RLock()
	defer mu.RUnlock()
	n, ok := nodes[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(n)
}

func nodesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mu.RLock()
		defer mu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(nodes)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	var n Node
	if json.NewDecoder(r.Body).Decode(&n) != nil || n.ID == "" || n.Kind == "" || strings.Contains(n.ID, "/") {
		http.Error(w, "invalid node", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, p := range n.Parents {
		if _, ok := nodes[p]; !ok {
			http.Error(w, "unknown parent: "+p, http.StatusUnprocessableEntity)
			return
		}
		if reaches(p, n.ID, map[string]bool{}) {
			http.Error(w, "cycle", http.StatusUnprocessableEntity)
			return
		}
	}
	if _, ok := nodes[n.ID]; ok {
		http.Error(w, "duplicate id", http.StatusConflict)
		return
	}
	nodes[n.ID] = n
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(n)
}

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok\n")) })
	http.HandleFunc("/nodes", nodesHandler)
	http.HandleFunc("/nodes/", nodeHandler)
	fmt.Println("lineage service on :8080")
	http.ListenAndServe(":8080", nil)
}
