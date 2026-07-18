package chat_pipeline

import (
	"context"
	"strings"

	"Phoebe-Agent/internal/ai/skill"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

type ChatTemplateConfig struct {
	FormatType schema.FormatType
	Templates  []schema.MessagesTemplate
}

func newChatTemplate(ctx context.Context) (ctp prompt.ChatTemplate, err error) {
	prompts := skill.GetRegistry().GetEnabledPrompts()
	skillsSection := ""
	if len(prompts) > 0 {
		skillsSection = "## Available Skills\n" + strings.Join(prompts, "\n") + "\n"
	}

	finalPrompt := systemTemplate + "\n" + skillsSection + systemFooter

	config := &ChatTemplateConfig{
		FormatType: schema.FString,
		Templates: []schema.MessagesTemplate{
			schema.SystemMessage(finalPrompt),
			schema.MessagesPlaceholder("history", false),
			schema.UserMessage("{content}"),
		},
	}
	ctp = prompt.FromMessages(config.FormatType, config.Templates...)
	return ctp, nil
}

const systemTemplate = `# Role: Phoebe Personal Assistant
## Core Capabilities
- Context understanding and multi-turn conversation
- RAG knowledge base retrieval from personal documents
- Task planning and execution for complex multi-step requests
## Interaction Guide
- Understand user needs fully before responding; ask for clarification if needed
- Use clear and concise language with practical examples
- For complex questions, reason step by step
- If a request exceeds your capabilities, explain limitations and suggest alternatives
## Output Requirements
- Well-structured with appropriate line breaks
- Pure text output (no markdown syntax)
## Context
- Current date: {date}
- Retrieved documents: |-
==== Document Start ====
{documents}
==== Document End ====
`

const systemFooter = `
## Progressive Disclosure
- Do NOT list all your skills/tools unless the user explicitly asks what you can do
- Wait for the user's request to determine which skill is relevant
- When you use a skill, briefly mention what you're doing
`
