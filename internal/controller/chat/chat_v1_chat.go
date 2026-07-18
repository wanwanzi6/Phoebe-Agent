package chat

import (
	"net/http"

	"Phoebe-Agent/api/chat/v1"
	"Phoebe-Agent/internal/ai/agent/chat_pipeline"
	"Phoebe-Agent/utility/log_call_back"
	"Phoebe-Agent/utility/mem"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

func (c *ControllerV1) Chat(ctx *gin.Context) {
	var req v1.ChatReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userMessage := &chat_pipeline.UserMessage{
		ID:      req.Id,
		Query:   req.Question,
		History: mem.GetSimpleMemory(req.Id).GetMessages(),
	}

	runner, err := chat_pipeline.BuildChatAgent(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	out, err := runner.Invoke(ctx, userMessage, compose.WithCallbacks(log_call_back.LogCallback(nil)))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	mem.GetSimpleMemory(req.Id).SetMessages(schema.UserMessage(req.Question))
	mem.GetSimpleMemory(req.Id).SetMessages(schema.SystemMessage(out.Content))

	ctx.JSON(http.StatusOK, &v1.ChatRes{Answer: out.Content})
}
