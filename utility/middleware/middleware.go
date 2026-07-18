package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware(c *gin.Context) {
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	if c.Request.Method == "OPTIONS" {
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Next()
}

type Response struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func ResponseMiddleware(c *gin.Context) {
	c.Next()

	if !c.IsAborted() {
		resp := Response{
			Message: "OK",
			Data:    c.Keys["response"],
		}
		if err, exists := c.Get("error"); exists {
			resp.Message = err.(error).Error()
		}
		c.JSON(http.StatusOK, resp)
	}
}
