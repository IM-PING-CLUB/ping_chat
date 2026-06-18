package service

import (
	"context"
	"sync"
	"time"
)

type MessageStore interface {
	Create(ctx context.Context, msg *Message) error
	UpdateStatus(ctx context.Context, messageID string, status string, failReason string) error
	Get(ctx context.Context, messageID string) (*Message, error)
}

// memoryMessageStore 是临时实现，用来先打通业务链路。
// 接口保持很小，后续替换成 MySQL、DynamoDB 或其他持久化存储时不需要改 service 逻辑。
type memoryMessageStore struct {
	mu       sync.RWMutex
	messages map[string]*Message
}

func NewMemoryMessageStore() MessageStore {
	return &memoryMessageStore{messages: map[string]*Message{}}
}

func (s *memoryMessageStore) Create(ctx context.Context, msg *Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *msg
	s.messages[msg.ID] = &cp
	return nil
}

func (s *memoryMessageStore) UpdateStatus(ctx context.Context, messageID string, status string, failReason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg, ok := s.messages[messageID]
	if !ok {
		return errMessageNotFound
	}
	now := time.Now()
	msg.Status = status
	msg.FailReason = failReason
	msg.UpdatedAt = now
	// 各状态时间分开记录，后续重试或修复任务可以识别卡在 queued/pushing 的消息。
	switch status {
	case MessageStatusQueued:
		msg.QueuedAt = &now
	case MessageStatusPushed:
		msg.PushedAt = &now
	case MessageStatusFailed:
		msg.FailedAt = &now
	}
	return nil
}

func (s *memoryMessageStore) Get(ctx context.Context, messageID string) (*Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	msg, ok := s.messages[messageID]
	if !ok {
		return nil, errMessageNotFound
	}
	cp := *msg
	return &cp, nil
}
