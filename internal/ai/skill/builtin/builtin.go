package builtin

import (
	"Phoebe-Agent/internal/ai/skill"

	"github.com/cloudwego/eino/components/tool"
)

func RegisterAll() {
	r := skill.GetRegistry()

	r.Register(&skill.Skill{
		ID:           "knowledge",
		Name:         "知识库",
		Description:  "从上传的个人文档中检索信息",
		SystemPrompt: "- Knowledge base: Retrieve information from uploaded personal documents. Use this when the user asks about content in their documents.",
	})

	r.Register(&skill.Skill{
		ID:           "web",
		Name:         "网络搜索",
		Description:  "搜索互联网获取实时信息",
		SystemPrompt: "- Web search: Search the internet for up-to-date information, news, or any topic not in the knowledge base.",
		Tools:        []tool.BaseTool{newSearchTool()},
	})

	r.Register(&skill.Skill{
		ID:           "weather",
		Name:         "天气查询",
		Description:  "查询全球任意城市的实时天气",
		SystemPrompt: "- Weather: Query current weather conditions for any city worldwide.",
		Tools:        []tool.BaseTool{newWeatherTool()},
	})

	r.Register(&skill.Skill{
		ID:           "notes",
		Name:         "笔记管理",
		Description:  "创建、阅读、列出和删除个人笔记",
		SystemPrompt: "- Notes: Create, read, list, and delete personal notes. Use this to help users remember information or organize thoughts.",
		Tools:        []tool.BaseTool{newNoteTool()},
	})

	r.Register(&skill.Skill{
		ID:           "time",
		Name:         "当前时间",
		Description:  "获取当前日期和时间",
		SystemPrompt: "",
		Tools:        []tool.BaseTool{newTimeTool()},
	})
}
