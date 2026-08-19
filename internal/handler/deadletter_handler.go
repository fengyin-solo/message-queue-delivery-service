package handler

import (
	"net/http"

	"mq/internal/model"
	"mq/pkg/httpx"
)

// registerDeadLetterRoutes 注册死信路由。
func (s *Server) registerDeadLetterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/dead-letters", s.createDeadLetter)
	mux.HandleFunc("GET /api/dead-letters", s.listDeadLetters)
	mux.HandleFunc("GET /api/dead-letters/{id}", s.getDeadLetter)
	mux.HandleFunc("PUT /api/dead-letters/{id}", s.updateDeadLetter)
	mux.HandleFunc("DELETE /api/dead-letters/{id}", s.deleteDeadLetter)

}

type createDeadLetterRequest struct {
	MessageID string `json:"message_id"`
	Reason string `json:"reason"`
	EnqueuedAt string `json:"enqueued_at"`
}

func (s *Server) createDeadLetter(w http.ResponseWriter, r *http.Request) {
	var req createDeadLetterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateDeadLetter(model.DeadLetter{
		MessageID: req.MessageID,
		Reason: req.Reason,
		EnqueuedAt: req.EnqueuedAt,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listDeadLetters(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DeadLetterFilter{
		MessageID: r.URL.Query().Get("message_id"),
	}
	items, total, err := s.svc.ListDeadLetters(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDeadLetter(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetDeadLetter(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateDeadLetterRequest struct {
	MessageID string `json:"message_id"`
	Reason string `json:"reason"`
	EnqueuedAt string `json:"enqueued_at"`
}

func (s *Server) updateDeadLetter(w http.ResponseWriter, r *http.Request) {
	var req updateDeadLetterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateDeadLetter(r.PathValue("id"), model.DeadLetter{
		MessageID: req.MessageID,
		Reason: req.Reason,
		EnqueuedAt: req.EnqueuedAt,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteDeadLetter(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteDeadLetter(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
