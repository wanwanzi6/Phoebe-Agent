package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ThinkChatModel ModelConfig `yaml:"ds_think_chat_model"`
	QuickChatModel ModelConfig `yaml:"ds_quick_chat_model"`
	EmbeddingModel ModelConfig `yaml:"doubao_embedding_model"`
	FileDir        string      `yaml:"file_dir"`
	McpURL         string      `yaml:"mcp_url"`
}

type ModelConfig struct {
	APIKey  string `yaml:"api_key"`
	BaseURL string `yaml:"base_url"`
	Model   string `yaml:"model"`
}

var cfg *Config

func Init(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	cfg = &Config{}
	return yaml.Unmarshal(data, cfg)
}

func Get() *Config {
	return cfg
}
