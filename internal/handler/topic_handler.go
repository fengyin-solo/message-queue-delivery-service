package handler

import (
	"net/http"

	"mq/internal/model"
	"mq/pkg/httpx"
)

// registerTopicRoutes 注册主题路由。
func (s *Server) registerTopicRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/topics", s.createTopic)
	mux.HandleFunc("GET /api/topics", s.listTopics)
	mux.HandleFunc("GET /api/topics/{id}", s.getTopic)
	mux.HandleFunc("PUT /api/topics/{id}", s.updateTopic)
	mux.HandleFunc("DELETE /api/topics/{id}", s.deleteTopic)

}

type createTopicRequest struct {
	Name string `json:"name"`
	Partitions int `json:"partitions"`
	Retention int `json:"retention"`
	Status string `json:"status"`
}

func (s *Server) createTopic(w http.ResponseWriter, r *http.Request) {
	var req createTopicRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateTopic(model.Topic{
		Name: req.Name,
		Partitions: req.Partitions,
		Retention: req.Retention,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listTopics(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TopicFilter{
		Name: r.URL.Query().Get("name"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListTopics(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTopic(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetTopic(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateTopicRequest struct {
	Name string `json:"name"`
	Partitions int `json:"partitions"`
	Retention int `json:"retention"`
	Status string `json:"status"`
}

func (s *Server) updateTopic(w http.ResponseWriter, r *http.Request) {
	var req updateTopicRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateTopic(r.PathValue("id"), model.Topic{
		Name: req.Name,
		Partitions: req.Partitions,
		Retention: req.Retention,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteTopic(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteTopic(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
