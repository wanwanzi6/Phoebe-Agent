package main

import (
	"Phoebe-Agent/internal/ai/skill/builtin"
	"Phoebe-Agent/internal/controller/chat"
	"Phoebe-Agent/utility/config"
	"Phoebe-Agent/utility/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := config.Init("manifest/config/config.yaml"); err != nil {
		panic(err)
	}

	builtin.RegisterAll()

	r := gin.Default()
	r.Use(middleware.CORSMiddleware)

	api := r.Group("/api")
	ctrl := chat.NewV1()
	api.POST("/chat", ctrl.Chat)
	api.POST("/chat_stream", ctrl.ChatStream)
	api.POST("/upload", ctrl.FileUpload)
	api.POST("/ai_ops", ctrl.AIOps)
	api.GET("/skills", ctrl.ListSkills)
	api.POST("/skills/enable", ctrl.EnableSkill)
	api.POST("/skills/disable", ctrl.DisableSkill)

	r.Run(":6872")
}
