package handler

import (
	"net/http"

	"mq/internal/model"
	"mq/pkg/httpx"
)

// registerMessageRoutes 注册消息路由。
func (s *Server) registerMessageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/messages", s.createMessage)
	mux.HandleFunc("GET /api/messages", s.listMessages)
	mux.HandleFunc("GET /api/messages/{id}", s.getMessage)
	mux.HandleFunc("PUT /api/messages/{id}", s.updateMessage)
	mux.HandleFunc("DELETE /api/messages/{id}", s.deleteMessage)

}

type createMessageRequest struct {
	TopicID string `json:"topic_id"`
	Key string `json:"key"`
	Payload string `json:"payload"`
	Status string `json:"status"`
}

func (s *Server) createMessage(w http.ResponseWriter, r *http.Request) {
	var req createMessageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateMessage(model.Message{
		TopicID: req.TopicID,
		Key: req.Key,
		Payload: req.Payload,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listMessages(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.MessageFilter{
		TopicID: r.URL.Query().Get("topic_id"),
		Key: r.URL.Query().Get("key"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListMessages(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getMessage(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetMessage(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateMessageRequest struct {
	TopicID string `json:"topic_id"`
	Key string `json:"key"`
	Payload string `json:"payload"`
	Status string `json:"status"`
}

func (s *Server) updateMessage(w http.ResponseWriter, r *http.Request) {
	var req updateMessageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateMessage(r.PathValue("id"), model.Message{
		TopicID: req.TopicID,
		Key: req.Key,
		Payload: req.Payload,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteMessage(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteMessage(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
