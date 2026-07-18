package main

import (
	"Phoebe-Agent/internal/ai/agent/plan_execute_replan"
	"context"
	"fmt"
)

func main() {
	ctx := context.Background()
	query := `
"1. You are an intelligent service alert analysis assistant. First call query_prometheus_alerts to get all active alerts."
"2. For each alert, call query_internal_docs to get the corresponding handling plan."
"3. Follow the internal documentation content for query and analysis, do not use any information outside the docs."
"4. For time-related parameters, first get current time via get_current_time tool, then pass parameters accordingly."
"5. For log queries, first get relevant log info through log tools with required region and log topic parameters."
"6. Summarize and analyze the information for each alert, then generate a comprehensive alert analysis report."`
	resp, detail, err := plan_execute_replan.BuildPlanAgent(ctx, query)
	if err != nil {
		panic(err)
	}
	fmt.Println("----- Final Response -----")
	fmt.Println(resp)
	fmt.Println("----- Final detail -----")
	fmt.Println(detail)
}
