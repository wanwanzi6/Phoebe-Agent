package chat

import (
	"net/http"

	"Phoebe-Agent/api/chat/v1"
	"Phoebe-Agent/internal/ai/skill"

	"github.com/gin-gonic/gin"
)

func (c *ControllerV1) ListSkills(ctx *gin.Context) {
	skills := skill.GetRegistry().ListAll()
	resp := make([]v1.SkillInfo, len(skills))
	for i, s := range skills {
		resp[i] = v1.SkillInfo{
			ID:          s.ID,
			Name:        s.Name,
			Description: s.Description,
			Enabled:     s.Enabled,
			ToolCount:   s.ToolCount,
		}
	}
	ctx.JSON(http.StatusOK, &v1.SkillListRes{Skills: resp})
}

func (c *ControllerV1) EnableSkill(ctx *gin.Context) {
	var req v1.SkillToggleReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	skill.GetRegistry().Enable(req.ID)
	ctx.JSON(http.StatusOK, &v1.SkillToggleRes{ID: req.ID, Enabled: true})
}

func (c *ControllerV1) DisableSkill(ctx *gin.Context) {
	var req v1.SkillToggleReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	skill.GetRegistry().Disable(req.ID)
	ctx.JSON(http.StatusOK, &v1.SkillToggleRes{ID: req.ID, Enabled: false})
}
