package main

import (
	"log"
	"net/http"
	"os"
	"strings"
)

type Node struct {
	ID    string
	Peers []string
	Store map[string]string
}

func main() {
	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		nodeID = "node-default"
	}

	peersEnv := os.Getenv("PEERS")
	var peers []string
	if peersEnv != "" {
		peers = strings.Split(peersEnv, ",")
	}

	node := &Node{
		ID:    nodeID,
		Peers: peers,
		Store: make(map[string]string),
	}

	log.Printf("Node started: %s\n", node.ID)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port

	// Health endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// PUT /key
	http.HandleFunc("/key", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "Only PUT allowed", http.StatusMethodNotAllowed)
			return
		}

		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")

		node.Store[key] = value

		log.Printf("[%s] Stored key=%s value=%s\n", node.ID, key, value)

		w.Write([]byte("OK"))
	})

	// GET /key/{id}
	http.HandleFunc("/key/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Only GET allowed", http.StatusMethodNotAllowed)
			return
		}

		key := r.URL.Path[len("/key/"):]

		value, exists := node.Store[key]
		if !exists {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		log.Printf("[%s] Retrieved key=%s value=%s\n", node.ID, key, value)

		w.Write([]byte(value))
	})

	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(addr, nil))
}
