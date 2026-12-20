package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

const (
	stockDataFile = "stockData.json"
	markFile      = "marks.json"
)

func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func loadFile(path string, out interface{}) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return json.Unmarshal([]byte("{}"), out)
		}
		return err
	}
	return json.Unmarshal(b, out)
}

func saveFile(path string, val interface{}) error {
	data, err := json.MarshalIndent(val, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// 日期转换：20261208 → 2026-12-08
func normalizeDate(s string) string {
	if len(s) == 8 && strings.Index(s, "-") == -1 {
		return fmt.Sprintf("%s-%s-%s", s[0:4], s[4:6], s[6:8])
	}
	return s
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":      true,
		"service": "board-proxy",
	})
}

func loadMarkHandler(w http.ResponseWriter, r *http.Request) {
	var list []map[string]any
	err := loadFile(markFile, &list)
	if err != nil {
		log.Println("load mark err:", err)
		http.Error(w, "load mark fail", http.StatusInternalServerError)
		return
	}
	// 统一日期格式
	for _, item := range list {
		if d, ok := item["date"].(string); ok {
			item["date"] = normalizeDate(d)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

func saveMarkHandler(w http.ResponseWriter, r *http.Request) {
	var body []map[string]any
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	err = saveFile(markFile, body)
	if err != nil {
		log.Println("save mark err:", err)
		http.Error(w, "save mark fail", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func loadDataHandler(w http.ResponseWriter, r *http.Request) {
	var data map[string]any
	err := loadFile(stockDataFile, &data)
	if err != nil {
		log.Println("load data err:", err)
		http.Error(w, "load data fail", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}

func saveDataHandler(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	err = saveFile(stockDataFile, body)
	if err != nil {
		log.Println("save data err:", err)
		http.Error(w, "save data fail", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", cors(pingHandler))
	mux.HandleFunc("GET /api/mark/load", cors(loadMarkHandler))
	mux.HandleFunc("POST /api/mark/save", cors(saveMarkHandler))
	mux.HandleFunc("GET /api/data/load", cors(loadDataHandler))
	mux.HandleFunc("POST /api/data/save", cors(saveDataHandler))

	addr := "127.0.0.1:8080"
	log.Println("server start on", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
