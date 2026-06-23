package service

import (
	"context"

	"ping_chat/apps/message/internal/config"
)

type MessageService interface {
	SyncAbly(ctx context.Context, input *AblySyncInput) error
	Stop()
}

type messageService struct {
	cfg *config.Config
}

func NewMessageService(cfg *config.Config) MessageService {
	return &messageService{cfg: cfg}
}

func (s *messageService) SyncAbly(ctx context.Context, input *AblySyncInput) error {
	// 占位接口：后续 message 模块真正接管 Ably 同步时在这里补实现。
	return nil
}

func (s *messageService) Stop() {
}
