package main

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/LYH2263/go-chktrail"
)

func main() {
	addr := flag.String("addr", ":8245", "listen")
	node := flag.String("node", "local", "node id")
	flag.Parse()

	tr, err := chktrail.New(chktrail.Options{NodeID: *node, AuditPath: "audit"})
	if err != nil {
		log.Fatal(err)
	}
	defer tr.Close()

	web := "web"
	if _, err := os.Stat(web); err != nil {
		web = filepath.Join("..", "..", "web")
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(web))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(web, "index.html"))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, tr.Health())
	})
	mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, tr.Stats())
	})
	mux.HandleFunc("/api/entries", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, tr.ListEntries())
	})
	mux.HandleFunc("/api/segments", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, tr.ListSegments())
	})
	mux.HandleFunc("/api/verify", func(w http.ResponseWriter, r *http.Request) {
		rep, err := tr.VerifyChain(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, rep)
	})
	mux.HandleFunc("/api/append", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		var req struct {
			SegmentID string `json:"segment_id"`
			Kind      string `json:"kind"`
			Payload   string `json:"payload"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		e, err := tr.Append(r.Context(), req.SegmentID, req.Kind, []byte(req.Payload))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, e)
	})
	mux.HandleFunc("/api/truncate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Keep uint64 `json:"keep"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if err := tr.Truncate(r.Context(), req.Keep); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]string{"status": "truncated"})
	})
	mux.HandleFunc("/api/seal/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/api/seal/")
		if id == "" {
			http.NotFound(w, r)
			return
		}
		seg, err := tr.SealSegment(context.Background(), id)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, seg)
	})
	mux.HandleFunc("/api/export", func(w http.ResponseWriter, r *http.Request) {
		snap, err := tr.ExportChain()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, snap)
	})

	log.Printf("chktraild %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
