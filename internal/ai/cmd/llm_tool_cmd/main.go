package main

import (
	"Phoebe-Agent/internal/ai/skill/builtin"
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()
	config := &openai.ChatModelConfig{
		APIKey:  "your-api-key",
		Model:   "deepseek-v3-1-terminus",
		BaseURL: "https://ark.cn-beijing.volces.com/api/v3",
	}
	chatModel, err := openai.NewChatModel(ctx, config)
	if err != nil {
		panic(err)
	}
	toolInfos := []*schema.ToolInfo{}
	testTools := []tool.BaseTool{
		builtin.NewSearchTool(),
		builtin.NewWeatherTool(),
		builtin.NewNoteTool(),
		builtin.NewTimeTool(),
	}
	for _, t := range testTools {
		info, err := t.Info(ctx)
		if err != nil {
			panic(err)
		}
		toolInfos = append(toolInfos, info)
	}

	err = chatModel.BindTools(toolInfos)
	if err != nil {
		panic(err)
	}

	chain := compose.NewChain[[]*schema.Message, *schema.Message]()
	chain.AppendChatModel(chatModel, compose.WithNodeName("chat_model"))

	agent, err := chain.Compile(ctx)
	if err != nil {
		panic(err)
	}
	resp, err := agent.Invoke(ctx, []*schema.Message{
		{
			Role:    schema.User,
			Content: "告诉我你有哪些工具可以使用",
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Content)
}
