package handler

import (
	"net/http"

	"mq/internal/model"
	"mq/pkg/httpx"
)

// registerDeliveryRoutes 注册投递记录路由。
func (s *Server) registerDeliveryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/deliveries", s.createDelivery)
	mux.HandleFunc("GET /api/deliveries", s.listDeliverys)
	mux.HandleFunc("GET /api/deliveries/{id}", s.getDelivery)
	mux.HandleFunc("PUT /api/deliveries/{id}", s.updateDelivery)
	mux.HandleFunc("DELETE /api/deliveries/{id}", s.deleteDelivery)

}

type createDeliveryRequest struct {
	MessageID string `json:"message_id"`
	SubscriberID string `json:"subscriber_id"`
	Attempts int `json:"attempts"`
	Status string `json:"status"`
	NextRetryAt string `json:"next_retry_at"`
	LastError string `json:"last_error"`
}

func (s *Server) createDelivery(w http.ResponseWriter, r *http.Request) {
	var req createDeliveryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateDelivery(model.Delivery{
		MessageID: req.MessageID,
		SubscriberID: req.SubscriberID,
		Attempts: req.Attempts,
		Status: req.Status,
		NextRetryAt: req.NextRetryAt,
		LastError: req.LastError,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listDeliverys(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DeliveryFilter{
		MessageID: r.URL.Query().Get("message_id"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListDeliverys(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDelivery(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetDelivery(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateDeliveryRequest struct {
	MessageID string `json:"message_id"`
	SubscriberID string `json:"subscriber_id"`
	Attempts int `json:"attempts"`
	Status string `json:"status"`
	NextRetryAt string `json:"next_retry_at"`
	LastError string `json:"last_error"`
}

func (s *Server) updateDelivery(w http.ResponseWriter, r *http.Request) {
	var req updateDeliveryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateDelivery(r.PathValue("id"), model.Delivery{
		MessageID: req.MessageID,
		SubscriberID: req.SubscriberID,
		Attempts: req.Attempts,
		Status: req.Status,
		NextRetryAt: req.NextRetryAt,
		LastError: req.LastError,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteDelivery(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteDelivery(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
