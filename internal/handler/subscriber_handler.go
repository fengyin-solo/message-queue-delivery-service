package handler

import (
	"net/http"

	"mq/internal/model"
	"mq/pkg/httpx"
)

// registerSubscriberRoutes 注册订阅者路由。
func (s *Server) registerSubscriberRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/subscribers", s.createSubscriber)
	mux.HandleFunc("GET /api/subscribers", s.listSubscribers)
	mux.HandleFunc("GET /api/subscribers/{id}", s.getSubscriber)
	mux.HandleFunc("PUT /api/subscribers/{id}", s.updateSubscriber)
	mux.HandleFunc("DELETE /api/subscribers/{id}", s.deleteSubscriber)

}

type createSubscriberRequest struct {
	TopicID string `json:"topic_id"`
	Name string `json:"name"`
	Endpoint string `json:"endpoint"`
	Filter string `json:"filter"`
}

func (s *Server) createSubscriber(w http.ResponseWriter, r *http.Request) {
	var req createSubscriberRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateSubscriber(model.Subscriber{
		TopicID: req.TopicID,
		Name: req.Name,
		Endpoint: req.Endpoint,
		Filter: req.Filter,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listSubscribers(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SubscriberFilter{
		TopicID: r.URL.Query().Get("topic_id"),
		Name: r.URL.Query().Get("name"),
	}
	items, total, err := s.svc.ListSubscribers(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSubscriber(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetSubscriber(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateSubscriberRequest struct {
	TopicID string `json:"topic_id"`
	Name string `json:"name"`
	Endpoint string `json:"endpoint"`
	Filter string `json:"filter"`
}

func (s *Server) updateSubscriber(w http.ResponseWriter, r *http.Request) {
	var req updateSubscriberRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateSubscriber(r.PathValue("id"), model.Subscriber{
		TopicID: req.TopicID,
		Name: req.Name,
		Endpoint: req.Endpoint,
		Filter: req.Filter,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteSubscriber(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteSubscriber(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
