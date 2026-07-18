package sse

import (
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Client struct {
	Id      string
	Context *gin.Context
}

type Service struct {
	clients sync.Map
}

func New() *Service {
	return &Service{}
}

func (s *Service) Create(c *gin.Context) (*Client, error) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	clientId := c.DefaultQuery("client_id", uuid.New().String())
	client := &Client{
		Id:      clientId,
		Context: c,
	}

	fmt.Fprintf(c.Writer, "id: %s\n", clientId)
	fmt.Fprintf(c.Writer, "event: connected\n")
	fmt.Fprintf(c.Writer, "data: {\"status\": \"connected\", \"client_id\": \"%s\"}\n\n", clientId)
	c.Writer.Flush()
	return client, nil
}

func (c *Client) SendToClient(eventType, data string) bool {
	msg := fmt.Sprintf(
		"id: %d\nevent: %s\ndata: %s\n\n",
		time.Now().UnixNano(), eventType, data,
	)
	fmt.Fprint(c.Context.Writer, msg)
	c.Context.Writer.Flush()
	return true
}
