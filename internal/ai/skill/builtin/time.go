package builtin

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type timeInput struct{}

type timeOutput struct {
	Success      bool   `json:"success"`
	Seconds      int64  `json:"seconds"`
	Timestamp    string `json:"timestamp"`
	Timezone     string `json:"timezone"`
	Message      string `json:"message"`
}

func newTimeTool() tool.BaseTool {
	return NewTimeTool()
}

func NewTimeTool() tool.BaseTool {
	t, err := utils.InferOptionableTool(
		"get_current_time",
		"Get current system time. Returns timestamp and timezone. Use this when you need to know the current date, time, or timezone.",
		func(ctx context.Context, input *timeInput, opts ...tool.Option) (output string, err error) {
			now := time.Now()
			out := timeOutput{
				Success:   true,
				Seconds:   now.Unix(),
				Timestamp: now.Format("2006-01-02 15:04:05"),
				Timezone:  "Asia/Shanghai",
				Message:   "Current time retrieved successfully",
			}
			b, _ := json.Marshal(out)
			log.Printf("Current time: %s", out.Timestamp)
			return string(b), nil
		})
	if err != nil {
		panic(err)
	}
	return t
}
