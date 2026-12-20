package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

const (
	addr     = "127.0.0.1:8080"
	markFile = "marks.json"
	cfgFile  = "config.json"
	cacheDir = "cache"
)

var allowHosts = map[string]bool{
	"jiuyangongshe.com": true,
}

type MarkItem struct {
	Date string `json:"date"`
	Type string `json:"type"` // bigyang / theme / ice
}

var markList []MarkItem

type Config struct {
	Cookie    string `json:"cookie"`
	UserAgent string `json:"userAgent"`
}

var cfg Config

func loadConfig() {
	b, err := os.ReadFile(cfgFile)
	if err != nil {
		if os.IsNotExist(err) {
			cfg = Config{
				Cookie:    "",
				UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			}
			saveConfig()
			return
		}
		log.Println("load config err:", err)
		return
	}
	_ = json.Unmarshal(b, &cfg)
}

func saveConfig() {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		log.Println("marshal config err:", err)
		return
	}
	_ = os.WriteFile(cfgFile, b, 0644)
}

func loadMarks() {
	b, err := os.ReadFile(markFile)
	if err != nil {
		if os.IsNotExist(err) {
			markList = []MarkItem{}
			saveMarks()
			return
		}
		log.Println("load marks err:", err)
		return
	}
	_ = json.Unmarshal(b, &markList)
}

func saveMarks() {
	b, err := json.MarshalIndent(markList, "", "  ")
	if err != nil {
		log.Println("marshal marks err:", err)
		return
	}
	_ = os.WriteFile(markFile, b, 0644)
}

func setCORS(h http.Header) {
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
	h.Set("Access-Control-Allow-Headers", "*")
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	setCORS(w.Header())
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "service": "board-proxy"})
}

func markSaveHandler(w http.ResponseWriter, r *http.Request) {
	setCORS(w.Header())
	if r.Method != "POST" {
		http.Error(w, "only post", 405)
		return
	}
	defer r.Body.Close()
	var list []MarkItem
	if err := json.NewDecoder(r.Body).Decode(&list); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	markList = list
	saveMarks()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func markLoadHandler(w http.ResponseWriter, r *http.Request) {
	setCORS(w.Header())
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(markList)
}

func proxyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		setCORS(w.Header())
		w.WriteHeader(204)
		return
	}
	targetRaw := r.URL.Query().Get("target")
	if targetRaw == "" {
		http.Error(w, "missing target param", 400)
		return
	}
	target, err := url.Parse(targetRaw)
	if err != nil || !allowHosts[target.Host] {
		http.Error(w, "forbidden host", 403)
		return
	}

	rp := httputil.NewSingleHostReverseProxy(target)
	origDirector := rp.Director
	rp.Director = func(req *http.Request) {
		origDirector(req)
		req.Header.Set("User-Agent", cfg.UserAgent)
		req.Header.Set("Cookie", cfg.Cookie)
	}
	rp.ModifyResponse = func(resp *http.Response) error {
		setCORS(resp.Header)
		return nil
	}
	setCORS(w.Header())
	rp.ServeHTTP(w, r)
}

func configPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "parse form fail", 400)
			return
		}
		cfg.Cookie = r.FormValue("cookie")
		cfg.UserAgent = r.FormValue("ua")
		saveConfig()
		fmt.Fprintf(w, `<p style="color:green">✅ 保存成功</p><a href="/config">返回</a>`)
		return
	}

	html := `
<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>代理配置</title>
<style>
body{font-family:system-ui;padding:20px;max-width:900px;margin:0 auto}
textarea{width:100%;height:180px;padding:8px;box-sizing:border-box}
input{width:100%;padding:8px;box-sizing:border-box}
button{margin-top:10px;padding:8px 16px}
</style>
</head>
<body>
<h3>韭研公社代理配置</h3>
<form method="post">
<label>Cookie：</label><br>
<textarea name="cookie">%s</textarea><br><br>
<label>User-Agent：</label><br>
<input name="ua" value="%s"><br>
<button type="submit">保存</button>
</form>
</body>
</html>
`
	fmt.Fprintf(w, html, cfg.Cookie, cfg.UserAgent)
}

func initDir() {
	_ = os.MkdirAll(cacheDir, 0755)
}

func main() {
	initDir()
	loadConfig()
	loadMarks()

	http.HandleFunc("/api/ping", pingHandler)
	http.HandleFunc("/api/mark/save", markSaveHandler)
	http.HandleFunc("/api/mark/load", markLoadHandler)
	http.HandleFunc("/proxy", proxyHandler)
	http.HandleFunc("/config", configPageHandler)

	log.Println("service running on", addr)
	log.Println("config page: http://127.0.0.1:8080/config")
	log.Println("proxy route: /proxy?target=xxx")
	log.Println("mark file:", markFile)
	log.Fatal(http.ListenAndServe(addr, nil))
}
