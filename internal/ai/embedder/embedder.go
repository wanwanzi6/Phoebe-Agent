package embedder

import (
	"Phoebe-Agent/utility/config"
	"context"
	"log"

	"github.com/cloudwego/eino-ext/components/embedding/dashscope"
	"github.com/cloudwego/eino/components/embedding"
)

func DoubaoEmbedding(ctx context.Context) (eb embedding.Embedder, err error) {
	cfg := config.Get().EmbeddingModel
	dim := 2048
	embedder, err := dashscope.NewEmbedder(ctx, &dashscope.EmbeddingConfig{
		Model:      cfg.Model,
		APIKey:     cfg.APIKey,
		Dimensions: &dim,
	})
	if err != nil {
		log.Printf("new embedder error: %v\n", err)
		return nil, err
	}
	return embedder, nil
}
