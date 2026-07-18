package main

import (
	"Phoebe-Agent/internal/controller/chat"
	"Phoebe-Agent/utility/config"
	"Phoebe-Agent/utility/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := config.Init("manifest/config/config.yaml"); err != nil {
		panic(err)
	}

	r := gin.Default()
	r.Use(middleware.CORSMiddleware)

	api := r.Group("/api")
	ctrl := chat.NewV1()
	api.POST("/chat", ctrl.Chat)
	api.POST("/chat_stream", ctrl.ChatStream)
	api.POST("/upload", ctrl.FileUpload)
	api.POST("/ai_ops", ctrl.AIOps)

	r.Run(":6872")
}
