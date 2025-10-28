package main

import (
	"fmt"
	"log"
	"os"

	"gen-sql/pkg/api"
	"gen-sql/pkg/config"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 从环境变量覆盖API密钥（可选）
	if apiKey := os.Getenv("QWEN_API_KEY"); apiKey != "" {
		cfg.Qwen.APIKey = apiKey
	}

	// 创建Gin引擎
	r := gin.Default()

	// 配置CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 静态文件服务
	r.Static("/static", "./web/static")
	r.StaticFile("/", "./web/index.html")

	// API路由
	apiGroup := r.Group("/api")
	{
		handler := api.NewHandler(cfg)
		apiGroup.POST("/generate-sql", handler.GenerateSQL)
		apiGroup.POST("/upload-schema", handler.UploadSchema)
		apiGroup.GET("/schema", handler.GetSchema)
	}

	// 启动服务器
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("服务器启动在 %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
