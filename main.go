package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

// 与看板前端约定的本地文件
const (
	stockFile = "stockData.json"
	markFile  = "marks.json"
)

// 跨域中间件：允许本地页面访问本机服务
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

// 读取数组文件；文件不存在或为空时返回空数组，不报错
func loadArray(path string) []json.RawMessage {
	b, err := os.ReadFile(path)
	if err != nil {
		return []json.RawMessage{}
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(b, &arr); err != nil {
		return []json.RawMessage{}
	}
	return arr
}

// 写入数组文件
func saveArray(path string, arr []json.RawMessage) error {
	if arr == nil {
		arr = []json.RawMessage{}
	}
	b, err := json.MarshalIndent(arr, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

// GET /api/ping —— 看板在线探测用
func pingHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"ok": true, "service": "board-proxy"})
}

// GET /api/stock —— 读取行情缓存（数组）
func loadStockHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, loadArray(stockFile))
}

// POST /api/stock —— 保存行情缓存（数组）
func saveStockHandler(w http.ResponseWriter, r *http.Request) {
	var arr []json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&arr); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := saveArray(stockFile, arr); err != nil {
		log.Println("save stock err:", err)
		http.Error(w, "save fail", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

// GET /api/marks —— 读取日期标记（数组）
func loadMarkHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, loadArray(markFile))
}

// POST /api/marks —— 保存日期标记（数组）
func saveMarkHandler(w http.ResponseWriter, r *http.Request) {
	var arr []json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&arr); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := saveArray(markFile, arr); err != nil {
		log.Println("save mark err:", err)
		http.Error(w, "save mark fail", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", cors(pingHandler))
	mux.HandleFunc("GET /api/stock", cors(loadStockHandler))
	mux.HandleFunc("POST /api/stock", cors(saveStockHandler))
	mux.HandleFunc("GET /api/marks", cors(loadMarkHandler))
	mux.HandleFunc("POST /api/marks", cors(saveMarkHandler))

	addr := "127.0.0.1:8080"
	log.Println("board-proxy server start on", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
