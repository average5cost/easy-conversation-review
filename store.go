package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// Store 内存存储 + JSON 文件持久化
type Store struct {
	mu            sync.RWMutex
	conversations []Conversation
	labels        map[string]*LabelResult
	labelsPath    string
}

// NewStore 加载原始对话和已有标签文件
func NewStore(conversationsPath, labelsPath string) (*Store, error) {
	convs, err := loadConversations(conversationsPath)
	if err != nil {
		return nil, fmt.Errorf("load conversations: %w", err)
	}

	labels, err := loadLabels(labelsPath)
	if err != nil {
		return nil, fmt.Errorf("load labels: %w", err)
	}

	return &Store{
		conversations: convs,
		labels:        labels,
		labelsPath:    labelsPath,
	}, nil
}

// GetConversations 分页获取对话列表
func (s *Store) GetConversations(page, pageSize int) ([]ConversationItem, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	total := len(s.conversations)
	start := (page - 1) * pageSize
	if start >= total {
		return []ConversationItem{}, total
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	items := make([]ConversationItem, 0, end-start)
	for i := start; i < end; i++ {
		c := s.conversations[i]
		_, labeled := s.labels[c.ID]
		items = append(items, ConversationItem{
			ID:      c.ID,
			Turns:   c.Turns,
			Labeled: labeled,
		})
	}
	return items, total
}

// GetConversation 获取单条对话详情（含标签）
func (s *Store) GetConversation(id string) (ConversationDetail, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, c := range s.conversations {
		if c.ID == id {
			return ConversationDetail{
				ID:    c.ID,
				Turns: c.Turns,
				Label: s.labels[id],
			}, true
		}
	}
	return ConversationDetail{}, false
}

// GetLabel 获取单条标签
func (s *Store) GetLabel(id string) (*LabelResult, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	l, ok := s.labels[id]
	return l, ok
}

// GetAllLabels 获取全部标签
func (s *Store) GetAllLabels() []LabelResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]LabelResult, 0, len(s.labels))
	for _, l := range s.labels {
		result = append(result, *l)
	}
	return result
}

// UpsertLabel 保存或更新标签，并立即持久化到 labels.json
func (s *Store) UpsertLabel(label LabelResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 设置时间戳
	if label.LabeledAt == "" {
		label.LabeledAt = time.Now().Format(time.RFC3339)
	}

	s.labels[label.ConversationID] = &label
	return s.saveLabelsLocked()
}

// Stats 获取打标进度统计
func (s *Store) Stats() StatsResp {
	s.mu.RLock()
	defer s.mu.RUnlock()

	total := len(s.conversations)
	labeled := len(s.labels)
	stats := StatsResp{
		Total:           total,
		Labeled:         labeled,
		Unlabeled:       total - labeled,
		ByAccurate:      make(map[string]int),
		ByOffTopic:      make(map[string]int),
		ByHallucination: make(map[string]int),
	}

	for _, l := range s.labels {
		stats.ByAccurate[l.IsAccurate]++
		stats.ByOffTopic[l.IsOffTopic]++
		stats.ByHallucination[l.HasHallucination]++
	}
	return stats
}

// Export 导出全部数据
func (s *Store) Export() ExportPayload {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]ConversationDetail, 0, len(s.conversations))
	for _, c := range s.conversations {
		items = append(items, ConversationDetail{
			ID:    c.ID,
			Turns: c.Turns,
			Label: s.labels[c.ID],
		})
	}
	return ExportPayload{
		Items:      items,
		ExportedAt: time.Now().Format(time.RFC3339),
	}
}

// saveLabelsLocked 持久化标签到文件（调用方需持有写锁）
func (s *Store) saveLabelsLocked() error {
	data, err := json.MarshalIndent(s.labels, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal labels: %w", err)
	}
	if err := os.WriteFile(s.labelsPath, data, 0644); err != nil {
		return fmt.Errorf("write labels file: %w", err)
	}
	return nil
}

// loadConversations 从 JSON 文件加载原始对话数据
func loadConversations(path string) ([]Conversation, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var convs []Conversation
	if err := json.Unmarshal(data, &convs); err != nil {
		return nil, fmt.Errorf("unmarshal conversations: %w", err)
	}

	// 去重校验：按 ID 去重，保留首次出现
	seen := make(map[string]bool, len(convs))
	deduped := make([]Conversation, 0, len(convs))
	for _, c := range convs {
		if !seen[c.ID] {
			seen[c.ID] = true
			deduped = append(deduped, c)
		}
	}
	return deduped, nil
}

// loadLabels 从 labels.json 加载已有标签（文件不存在则返回空 map）
func loadLabels(path string) (map[string]*LabelResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]*LabelResult), nil
		}
		return nil, fmt.Errorf("read labels file: %w", err)
	}

	var m map[string]*LabelResult
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("unmarshal labels: %w", err)
	}
	if m == nil {
		m = make(map[string]*LabelResult)
	}
	return m, nil
}
