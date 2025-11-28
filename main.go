package main

import (
	"log"
	"mime"
	"net/http"
)

func init() {
	// 确保 MIME 类型正确
	mime.AddExtensionType(".js", "application/javascript")
	mime.AddExtensionType(".css", "text/css")
	mime.AddExtensionType(".ttf", "font/ttf")
	mime.AddExtensionType(".woff", "font/woff")
	mime.AddExtensionType(".woff2", "font/woff2")
}

func main() {
	// 初始化数据库
	if err := InitDB(); err != nil {
		log.Fatal("数据库初始化失败:", err)
	}
	defer db.Close()

	// 静态文件服务
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// API路由
	http.HandleFunc("/api/scripts", handleScripts)
	http.HandleFunc("/api/scripts/", handleScriptByID)
	http.HandleFunc("/api/settings", handleSettings)
	http.HandleFunc("/api/loader.js", handleLoader)

	// 页面路由
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/admin", handleAdmin)

	log.Println("服务启动在 http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
