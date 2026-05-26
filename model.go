package main

// --- 输入解析层 ---

// Turn 单轮对话（一问一答）
type Turn struct {
	Role    string `json:"role"`    // "user" | "assistant"
	Content string `json:"content"` // 消息正文
}

// Conversation 原始对话（映射 conversations.json）
type Conversation struct {
	ID    string `json:"id"`
	Turns []Turn `json:"turns"`
}

// --- 打标结果层 ---

// LabelResult 单条对话的质量标签
type LabelResult struct {
	ConversationID   string `json:"conversation_id"`
	IsAccurate       string `json:"is_accurate"`       // "是" | "否" | "部分准确"
	IsOffTopic       string `json:"is_off_topic"`      // "否" | "完全跑题" | "部分跑题"
	HasHallucination string `json:"has_hallucination"` // "否" | "是"
	Notes            string `json:"notes"`
	LabeledAt        string `json:"labeled_at"`
}

// --- API 响应层 ---

// ConversationItem 列表接口返回的对话条目（携带是否已打标）
type ConversationItem struct {
	ID      string `json:"id"`
	Turns   []Turn `json:"turns"`
	Labeled bool   `json:"labeled"`
}

// ConversationDetail 详情接口返回（对话 + 已有标签）
type ConversationDetail struct {
	ID    string       `json:"id"`
	Turns []Turn       `json:"turns"`
	Label *LabelResult `json:"label,omitempty"`
}

// PaginatedResp 分页响应
type PaginatedResp struct {
	Data       any `json:"data"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// StatsResp 打标进度统计
type StatsResp struct {
	Total           int            `json:"total"`
	Labeled         int            `json:"labeled"`
	Unlabeled       int            `json:"unlabeled"`
	ByAccurate      map[string]int `json:"by_accurate"`
	ByOffTopic      map[string]int `json:"by_off_topic"`
	ByHallucination map[string]int `json:"by_hallucination"`
}

// SuggestionsResp 前端下拉选项建议值
type SuggestionsResp struct {
	IsAccurateOptions       []string `json:"is_accurate_options"`
	IsOffTopicOptions       []string `json:"is_off_topic_options"`
	HasHallucinationOptions []string `json:"has_hallucination_options"`
}

// ExportPayload 导出数据
type ExportPayload struct {
	Items      []ConversationDetail `json:"items"`
	ExportedAt string               `json:"exported_at"`
}
