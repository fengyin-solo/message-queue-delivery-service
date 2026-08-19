package handler

import (
	"net/http"

	"mq/pkg/httpx"
)

func (s *Server) registerMQExtraRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/topics/{id}/messages", s.produceMessage)
	mux.HandleFunc("POST /api/messages/{id}/deliver", s.deliverMessage)
	mux.HandleFunc("POST /api/messages/{id}/ack", s.ackMessage)
	mux.HandleFunc("POST /api/deliveries/{id}/retry", s.retryDelivery)
	mux.HandleFunc("GET /api/topics/{id}/stats", s.topicStats)
	mux.HandleFunc("POST /api/groups/{id}/offset", s.advanceOffset)
}

type produceMessageRequest struct {
	Key     string `json:"key"`
	Payload string `json:"payload"`
}

func (s *Server) produceMessage(w http.ResponseWriter, r *http.Request) {
	var req produceMessageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	msg, err := s.svc.ProduceMessage(r.PathValue("id"), req.Key, req.Payload)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, msg)
}

type deliverMessageRequest struct {
	SubscriberID string `json:"subscriber_id"`
}

func (s *Server) deliverMessage(w http.ResponseWriter, r *http.Request) {
	var req deliverMessageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.DeliverMessage(r.PathValue("id"), req.SubscriberID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, d)
}

func (s *Server) ackMessage(w http.ResponseWriter, r *http.Request) {
	msg, err := s.svc.AckMessage(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, msg)
}

type retryDeliveryRequest struct {
	Error string `json:"error"`
}

func (s *Server) retryDelivery(w http.ResponseWriter, r *http.Request) {
	var req retryDeliveryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.RetryDelivery(r.PathValue("id"), req.Error)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) topicStats(w http.ResponseWriter, r *http.Request) {
	st, err := s.svc.TopicStats(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, st)
}

type advanceOffsetRequest struct {
	Offset int64 `json:"offset"`
}

func (s *Server) advanceOffset(w http.ResponseWriter, r *http.Request) {
	var req advanceOffsetRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	g, err := s.svc.AdvanceGroupOffset(r.PathValue("id"), req.Offset)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, g)
}
