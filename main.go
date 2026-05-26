package main

import (
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

//go:embed frontend/*
var frontendFS embed.FS

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	store, err := NewStore("任务一_conversations.json", "labels.json")
	if err != nil {
		log.Fatalf("❌ 初始化存储失败: %v", err)
	}

	stats := store.Stats()
	log.Printf("📂 已加载 %d 条对话数据", stats.Total)
	if stats.Labeled > 0 {
		log.Printf("🏷️  已恢复 %d 条历史标签记录", stats.Labeled)
	}

	h := &Handler{store: store}
	mux := http.NewServeMux()

	// API 路由
	mux.HandleFunc("/api/conversations", h.ServeConversations)
	mux.HandleFunc("/api/conversations/", h.ServeConversations)
	mux.HandleFunc("/api/labels", h.ServeLabels)
	mux.HandleFunc("/api/labels/", h.ServeLabels)
	mux.HandleFunc("/api/export", h.ServeExport)
	mux.HandleFunc("/api/stats", h.ServeStats)
	mux.HandleFunc("/api/suggestions", h.ServeSuggestions)

	// 前端 SPA
	frontendHTML, err := frontendFS.ReadFile("frontend/index.html")
	if err != nil {
		log.Fatalf("❌ 读取前端资源失败: %v", err)
	}
	log.Printf("🎨 前端 SPA 已嵌入 (%.1f KB)", float64(len(frontendHTML))/1024)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(frontendHTML)
	})

	// 优雅退出
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		log.Println("🛑 服务已停止")
		os.Exit(0)
	}()

	addr := ":8080"
	log.Printf("🚀 0101 智能客服对话质量打标工具 已启动")
	log.Printf("   本地访问: http://localhost%s", addr)
	log.Printf("   退出: Ctrl+C")
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if err := http.ListenAndServe(addr, loggingMiddleware(mux)); err != nil {
		log.Fatalf("❌ 服务启动失败: %v", err)
	}
}

// loggingMiddleware 请求日志中间件
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wr := &responseWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(wr, r)
		elapsed := time.Since(start)

		// 跳过 favicon 请求的日志
		if r.URL.Path == "/favicon.ico" {
			return
		}

		statusColor := "🟢"
		if wr.status >= 400 {
			statusColor = "🟡"
		}
		if wr.status >= 500 {
			statusColor = "🔴"
		}

		log.Printf("%s %3d | %7s | %-6s %s",
			statusColor,
			wr.status,
			fmt.Sprintf("%.1fms", float64(elapsed.Microseconds())/1000),
			r.Method,
			r.URL.Path,
		)
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
