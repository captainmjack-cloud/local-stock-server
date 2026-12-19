package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
)

const (
	port      = "127.0.0.1:8080"
	markFile  = "marks.json"
	stockFile = "stockData.json"
)

func readJSON(path string) []interface{} {
	data, err := os.ReadFile(path)
	if err != nil {
		return []interface{}{}
	}
	var arr []interface{}
	_ = json.Unmarshal(data, &arr)
	return arr
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

func cors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func handler(w http.ResponseWriter, r *http.Request) {
	cors(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(200)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	switch r.URL.Path {
	case "/api/marks":
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(readJSON(markFile))
			return
		}
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			var list []interface{}
			_ = json.Unmarshal(body, &list)
			err := writeJSON(markFile, list)
			if err != nil {
				http.Error(w, `{"ok":false}`, 500)
				return
			}
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
	case "/api/stock":
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(readJSON(stockFile))
			return
		}
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			var list []interface{}
			_ = json.Unmarshal(body, &list)
			err := writeJSON(stockFile, list)
			if err != nil {
				http.Error(w, `{"ok":false}`, 500)
				return
			}
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
	}
	http.Error(w, `{"error":"not found"}`, 404)
}

func main() {
	http.HandleFunc("/", handler)
	log.Println("本地服务启动：http://127.0.0.1:8080")
	log.Println("标记文件：", markFile)
	log.Println("行情文件：", stockFile)
	log.Fatal(http.ListenAndServe(port, nil))
}
