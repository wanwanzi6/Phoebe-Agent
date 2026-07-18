package chat

import (
	"errors"
	"net/http"

	"Phoebe-Agent/api/chat/v1"
	"Phoebe-Agent/internal/ai/agent/plan_execute_replan"

	"github.com/gin-gonic/gin"
)

func (c *ControllerV1) AIOps(ctx *gin.Context) {
	query := `
"1. You are an intelligent service alert analysis assistant. First call query_prometheus_alerts to get all active alerts."
"2. For each alert, call query_internal_docs to get the corresponding handling plan."
"3. Follow the internal documentation content for query and analysis."
"4. For time-related parameters, first get current time via get_current_time tool."
"5. For log queries, first get relevant log info through log tools."
"6. Summarize and analyze the information for each alert, then generate a comprehensive alert analysis report."
`
	resp, detail, err := plan_execute_replan.BuildPlanAgent(ctx, query)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if resp == "" {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": errors.New("internal error").Error()})
		return
	}
	ctx.JSON(http.StatusOK, &v1.AIOpsRes{Result: resp, Detail: detail})
}
