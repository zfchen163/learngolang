package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// 静态文件服务器
	fs := http.FileServer(http.Dir("."))
	http.Handle("/", fs)

	port := ":8091"
	fmt.Printf("🎯 算法可视化平台启动在 http://localhost%s\n", port)
	fmt.Println("📊 4个经典算法，全部可交互")
	fmt.Println("⚡ 快速排序 | 🔍 二分查找 | 🗺️ A*寻路 | 🎒 背包问题")
	
	log.Fatal(http.ListenAndServe(port, nil))
}
