package builtin

import (
	"context"

	"github.com/cloudwego/eino-ext/components/tool/duckduckgo/v2"
	"github.com/cloudwego/eino/components/tool"
)

func newSearchTool() tool.BaseTool {
	return NewSearchTool()
}

func NewSearchTool() tool.BaseTool {
	config := &duckduckgo.Config{}
	bt, err := duckduckgo.NewTextSearchTool(context.Background(), config)
	if err != nil {
		panic(err)
	}
	return bt
}
