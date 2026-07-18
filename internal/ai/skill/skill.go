package skill

import (
	"sync"

	"github.com/cloudwego/eino/components/tool"
)

type Skill struct {
	ID           string
	Name         string
	Description  string
	SystemPrompt string
	Tools        []tool.BaseTool
}

type SkillInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	ToolCount   int    `json:"tool_count"`
}

type Registry struct {
	mu      sync.RWMutex
	skills  map[string]*Skill
	enabled map[string]bool
}

var global *Registry

func init() {
	global = NewRegistry()
}

func GetRegistry() *Registry {
	return global
}

func NewRegistry() *Registry {
	return &Registry{
		skills:  make(map[string]*Skill),
		enabled: make(map[string]bool),
	}
}

func (r *Registry) Register(s *Skill) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.skills[s.ID] = s
	r.enabled[s.ID] = true
}

func (r *Registry) Enable(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.enabled[id] = true
}

func (r *Registry) Disable(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.enabled[id] = false
}

func (r *Registry) IsEnabled(id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.enabled[id]
}

func (r *Registry) GetEnabledTools() []tool.BaseTool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var tools []tool.BaseTool
	for id := range r.enabled {
		if r.enabled[id] {
			if s, ok := r.skills[id]; ok {
				tools = append(tools, s.Tools...)
			}
		}
	}
	return tools
}

func (r *Registry) GetEnabledPrompts() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var prompts []string
	for id := range r.enabled {
		if r.enabled[id] {
			if s, ok := r.skills[id]; ok && s.SystemPrompt != "" {
				prompts = append(prompts, s.SystemPrompt)
			}
		}
	}
	return prompts
}

func (r *Registry) ListAll() []SkillInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var list []SkillInfo
	for id, s := range r.skills {
		list = append(list, SkillInfo{
			ID:          id,
			Name:        s.Name,
			Description: s.Description,
			Enabled:     r.enabled[id],
			ToolCount:   len(s.Tools),
		})
	}
	return list
}
