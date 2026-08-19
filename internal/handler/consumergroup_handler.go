package handler

import (
	"net/http"

	"mq/internal/model"
	"mq/pkg/httpx"
)

// registerConsumerGroupRoutes 注册消费组路由。
func (s *Server) registerConsumerGroupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/groups", s.createConsumerGroup)
	mux.HandleFunc("GET /api/groups", s.listConsumerGroups)
	mux.HandleFunc("GET /api/groups/{id}", s.getConsumerGroup)
	mux.HandleFunc("PUT /api/groups/{id}", s.updateConsumerGroup)
	mux.HandleFunc("DELETE /api/groups/{id}", s.deleteConsumerGroup)

}

type createConsumerGroupRequest struct {
	TopicID string `json:"topic_id"`
	Name string `json:"name"`
	Offset int64 `json:"offset"`
	Members []string `json:"members"`
}

func (s *Server) createConsumerGroup(w http.ResponseWriter, r *http.Request) {
	var req createConsumerGroupRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateConsumerGroup(model.ConsumerGroup{
		TopicID: req.TopicID,
		Name: req.Name,
		Offset: req.Offset,
		Members: req.Members,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listConsumerGroups(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ConsumerGroupFilter{
		TopicID: r.URL.Query().Get("topic_id"),
		Name: r.URL.Query().Get("name"),
	}
	items, total, err := s.svc.ListConsumerGroups(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getConsumerGroup(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetConsumerGroup(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateConsumerGroupRequest struct {
	TopicID string `json:"topic_id"`
	Name string `json:"name"`
	Offset int64 `json:"offset"`
	Members []string `json:"members"`
}

func (s *Server) updateConsumerGroup(w http.ResponseWriter, r *http.Request) {
	var req updateConsumerGroupRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateConsumerGroup(r.PathValue("id"), model.ConsumerGroup{
		TopicID: req.TopicID,
		Name: req.Name,
		Offset: req.Offset,
		Members: req.Members,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteConsumerGroup(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteConsumerGroup(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
