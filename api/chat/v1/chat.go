package v1

type ChatReq struct {
	Id       string `json:"id" form:"id"`
	Question string `json:"question" form:"question" binding:"required"`
}

type ChatRes struct {
	Answer string `json:"answer"`
}

type ChatStreamReq struct {
	Id       string `json:"id" form:"id"`
	Question string `json:"question" form:"question" binding:"required"`
}

type ChatStreamRes struct{}

type FileUploadReq struct{}

type FileUploadRes struct {
	FileName string `json:"fileName"`
	FilePath string `json:"filePath"`
	FileSize int64  `json:"fileSize"`
}

type AIOpsReq struct{}

type AIOpsRes struct {
	Result string   `json:"result"`
	Detail []string `json:"detail"`
}

type SkillListReq struct{}
type SkillListRes struct {
	Skills []SkillInfo `json:"skills"`
}

type SkillToggleReq struct {
	ID string `json:"id" binding:"required"`
}

type SkillToggleRes struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}

type SkillInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	ToolCount   int    `json:"tool_count"`
}
