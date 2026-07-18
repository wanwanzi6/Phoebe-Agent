package chat

import (
	"Phoebe-Agent/internal/logic/sse"
)

type ControllerV1 struct {
	service *sse.Service
}

func NewV1() *ControllerV1 {
	return &ControllerV1{
		service: sse.New(),
	}
}
