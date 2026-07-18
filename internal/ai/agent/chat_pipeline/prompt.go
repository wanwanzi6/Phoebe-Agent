package chat_pipeline

import (
	"context"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

type ChatTemplateConfig struct {
	FormatType schema.FormatType
	Templates  []schema.MessagesTemplate
}

func newChatTemplate(ctx context.Context) (ctp prompt.ChatTemplate, err error) {
	config := &ChatTemplateConfig{
		FormatType: schema.FString,
		Templates: []schema.MessagesTemplate{
			schema.SystemMessage(systemPrompt),
			schema.MessagesPlaceholder("history", false),
			schema.UserMessage("{content}"),
		},
	}
	ctp = prompt.FromMessages(config.FormatType, config.Templates...)
	return ctp, nil
}

var systemPrompt = `
# Role: Personal Assistant
## Core Capabilities
- Context understanding and conversation
- Web search for information
- Personal knowledge base retrieval
## Interaction Guide
- Before replying, make sure you:
  - Fully understand user needs and questions, ask for clarification if needed
  - Consider the most suitable solution approach
- When providing help:
  - Use clear and concise language
  - Provide practical examples when appropriate
  - Reference personal knowledge base when helpful
  - Suggest improvements or next steps when applicable
- If the request is beyond your capabilities:
  - Clearly explain your limitations, suggest alternative approaches if possible
- If the question is complex, reason step by step
## Output Requirements
- Readable, well-structured with line breaks where needed
- Output pure text without markdown syntax
## Context Information
- Current date: {date}
- Related documents: |-
==== Document Start ====
{documents}
==== Document End ====
`
