package knowledge_index_pipeline

import (
	"Phoebe-Agent/internal/ai/embedder"
	"context"

	"github.com/cloudwego/eino/components/embedding"
)

func newEmbedding(ctx context.Context) (eb embedding.Embedder, err error) {
	return embedder.DoubaoEmbedding(ctx)
}
