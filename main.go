package main

import (
	"log"

	"rag_demo/internal/app"
	"rag_demo/internal/config"

	"github.com/joho/godotenv"
)

func main() {
	// 设置日志格式
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting RAG Demo System...")

	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: Error loading .env file")
	}

	// 加载配置
	cfg := config.LoadConfig()

	// 创建应用
	application, err := app.NewApplication(cfg)
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}
	if err := application.Run(); err != nil {
		log.Fatalf("Failed to run application: %v", err)
	}

	log.Println("RAG Demo System stopped")
}
