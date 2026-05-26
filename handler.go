package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// Handler HTTP 请求处理器
type Handler struct {
	store *Store
}

// ServeHTTP 路由分发（用于注册到 http.ServeMux）
func (h *Handler) ServeConversations(w http.ResponseWriter, r *http.Request) {
	// 路径: /api/conversations 或 /api/conversations/{id}
	id := strings.TrimPrefix(r.URL.Path, "/api/conversations")
	id = strings.TrimPrefix(id, "/")

	switch {
	case id == "" && r.Method == http.MethodGet:
		h.listConversations(w, r)
	case id != "" && r.Method == http.MethodGet:
		h.getConversation(w, r, id)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (h *Handler) ServeLabels(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/labels")
	id = strings.TrimPrefix(id, "/")

	switch {
	case id == "" && r.Method == http.MethodGet:
		h.listLabels(w, r)
	case id == "" && r.Method == http.MethodPost:
		h.upsertLabel(w, r)
	case id != "" && r.Method == http.MethodGet:
		h.getLabel(w, r, id)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

// --- 实现各接口 ---

func (h *Handler) listConversations(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	items, total := h.store.GetConversations(page, pageSize)
	totalPages := (total + pageSize - 1) / pageSize

	writeJSON(w, http.StatusOK, PaginatedResp{
		Data:       items,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	})
}

func (h *Handler) getConversation(w http.ResponseWriter, r *http.Request, id string) {
	detail, ok := h.store.GetConversation(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "conversation not found"})
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) listLabels(w http.ResponseWriter, r *http.Request) {
	labels := h.store.GetAllLabels()
	writeJSON(w, http.StatusOK, labels)
}

func (h *Handler) getLabel(w http.ResponseWriter, r *http.Request, id string) {
	label, ok := h.store.GetLabel(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "label not found"})
		return
	}
	writeJSON(w, http.StatusOK, label)
}

func (h *Handler) upsertLabel(w http.ResponseWriter, r *http.Request) {
	var label LabelResult
	if err := json.NewDecoder(r.Body).Decode(&label); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	defer r.Body.Close()

	if label.ConversationID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "conversation_id is required"})
		return
	}

	// 校验对话是否存在
	if _, ok := h.store.GetConversation(label.ConversationID); !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "conversation not found"})
		return
	}

	if err := h.store.UpsertLabel(label); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "save failed: " + err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) ServeExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	payload := h.store.Export()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=export.json")
	json.NewEncoder(w).Encode(payload)
}

func (h *Handler) ServeStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, h.store.Stats())
}

func (h *Handler) ServeSuggestions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, SuggestionsResp{
		IsAccurateOptions:       []string{"是", "否", "部分准确"},
		IsOffTopicOptions:       []string{"否", "完全跑题", "部分跑题"},
		HasHallucinationOptions: []string{"否", "是"},
	})
}

// --- 工具函数 ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
