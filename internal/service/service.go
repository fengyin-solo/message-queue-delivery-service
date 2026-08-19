// Package service 实现业务逻辑层。
package service

import (
	"mq/internal/config"
	"mq/internal/store"
	"mq/pkg/logger"
)

// Service 业务服务聚合体。
type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
}

// New 构造业务服务。
func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg}
}
