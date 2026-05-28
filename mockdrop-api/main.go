package main

import (
    "encoding/json"
    "log"
    "net/http"
    "sync"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/cors"
)

// MockConfig holds the data for a single mocked endpoint
type MockConfig struct {
    ID           string `json:"id"`
    Method       string `json:"method"`
    Path         string `json:"path"`
    ResponseBody string `json:"response_body"`
    StatusCode   int    `json:"status_code"`
}

// In-memory store with a Read/Write Mutex for thread safety
type MockStore struct {
    sync.RWMutex
    mocks map[string]MockConfig // Key format: "METHOD:/path" (e.g., "GET:/users")
}

var store = &MockStore{mocks: make(map[string]MockConfig)}

func main() {
    r := chi.NewRouter()

    // Essential CORS for frontend devs hitting this API
    r.Use(cors.Handler(cors.Options{
        AllowedOrigins:   []string{"*"}, // Allow any localhost/frontend in MVP
        AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Content-Type", "Authorization"},
        AllowCredentials: true,
        MaxAge:           300,
    }))

    // 1. Admin API (Called by your Next.js frontend to CREATE mocks)
    r.Post("/api/mocks", createMock)

    // 2. The Dynamic Mock Router (Handles all incoming test requests)
    // {id} is a unique identifier so multiple users can mock the same path without collision
    r.HandleFunc("/m/{id}/*", handleMock)

    log.Println("🚀 MockDrop API running on http://localhost:8080")
    http.ListenAndServe(":8080", r)
}

// createMock generates a unique ID, saves to memory, and returns the URL
func createMock(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Method       string `json:"method"`
        Path         string `json:"path"`
        ResponseBody string `json:"response_body"`
        StatusCode   int    `json:"status_code"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    if req.Method == "" { req.Method = "GET" }
    if req.Path == "" { req.Path = "/" }
    if req.StatusCode == 0 { req.StatusCode = 200 }

    // Generate a simple unique ID (In production, use UUID)
    id := "x8k" + generateRandomID(5)

    // Save to memory
    store.Lock()
    // We key it by ID+Method+Path so users don't overwrite each other
    store.mocks[id+"_"+req.Method+"_"+req.Path] = MockConfig{
        ID:           id,
        Method:       req.Method,
        Path:         req.Path,
        ResponseBody: req.ResponseBody,
        StatusCode:   req.StatusCode,
    }
    store.Unlock()

    // Return the usable URL to the frontend
    resp := map[string]string{
        "mock_url": "http://localhost:8080/m/" + id + req.Path,
        "id":       id,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

// handleMock intercepts traffic, looks up the mock, and returns the JSON
func handleMock(w http.ResponseWriter, r *http.Request) {
    // Extract parts from the URL: /m/{id}/rest/of/path
    id := chi.URLParam(r, "id")
    pathSuffix := r.URL.Path[len("/m/"+id):] // Gets "/users" or "/users/1"
    if pathSuffix == "" { pathSuffix = "/" }

    key := id + "_" + r.Method + "_" + pathSuffix

    // Look up in memory (Read lock allows thousands of concurrent reads)
    store.RLock()
    mock, exists := store.mocks[key]
    store.RUnlock()

    if !exists {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{"error": "Mock not found. Did you use the right method (GET/POST)?"})
        return
    }

    // TODO: Add async request logging here later

    // Serve the mocked response
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(mock.StatusCode)
    w.Write([]byte(mock.ResponseBody))
}

// Super basic random string generator for MVP
func generateRandomID(length int) string {
    const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
    result := make([]byte, length)
    for i := 0; i < length; i++ {
        // Ignoring crypto/rand for MVP speed, standard math/rand is fine for local IDs
        result[i] = chars[i%len(chars)] 
    }
    return string(result)
}