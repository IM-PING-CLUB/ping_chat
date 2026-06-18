package service

import (
	"context"
	"time"

	"ping_chat/apps/message/internal/config"
	"ping_chat/pkg/utils"
)

type MessageService interface {
	Send(ctx context.Context, input SendInput) (*SendResp, error)
	BatchSend(ctx context.Context, input BatchSendInput) (*SendResp, error)
	Stop()
}

type messageService struct {
	cfg        *config.Config
	auth       Authenticator
	store      MessageStore
	dispatcher Dispatcher
}

func NewMessageService(cfg *config.Config, auth Authenticator, store MessageStore, dispatcher Dispatcher) MessageService {
	// dispatcher 随 service 构造启动，整体启停仍由上层 server 生命周期管理。
	dispatcher.Start()
	return &messageService{cfg: cfg, auth: auth, store: store, dispatcher: dispatcher}
}

func (s *messageService) Send(ctx context.Context, input SendInput) (*SendResp, error) {
	return s.createMessages(ctx, input.JWTToken, []MessageInput{input.Message})
}

func (s *messageService) BatchSend(ctx context.Context, input BatchSendInput) (*SendResp, error) {
	if len(input.Messages) == 0 {
		return nil, errMessagesEmpty
	}
	return s.createMessages(ctx, input.JWTToken, input.Messages)
}

func (s *messageService) Stop() {
	s.dispatcher.Stop()
}

func (s *messageService) createMessages(ctx context.Context, jwtToken string, inputs []MessageInput) (*SendResp, error) {
	// 一个请求只做一次鉴权；之后每个 payload 都会变成独立的 message 记录和投递状态。
	payload, err := s.auth.Authenticate(ctx, jwtToken)
	if err != nil {
		return nil, err
	}

	acks := make([]MessageAck, 0, len(inputs))
	for _, input := range inputs {
		if err = validateMessageInput(input); err != nil {
			return nil, err
		}

		msg := newMessage(input, payload)
		if err = s.store.Create(ctx, msg); err != nil {
			return nil, err
		}
		// 这里完成 stored -> queued；后续 queued -> pushing -> pushed/failed 由 dispatcher 负责。
		if err = s.dispatcher.Enqueue(ctx, msg); err != nil {
			_ = s.store.UpdateStatus(ctx, msg.ID, MessageStatusFailed, err.Error())
			return nil, err
		}

		acks = append(acks, MessageAck{
			MessageID:   msg.ID,
			ClientMsgID: msg.ClientMsgID,
			Status:      MessageStatusQueued,
		})
	}

	return &SendResp{Messages: acks}, nil
}

func validateMessageInput(input MessageInput) error {
	if input.Channel == "" {
		return errChannelEmpty
	}
	if input.EventName == "" {
		return errEventEmpty
	}
	if input.Payload == nil {
		return errPayloadEmpty
	}
	return nil
}

func newMessage(input MessageInput, auth *AuthPayload) *Message {
	now := time.Now()
	// Message 是与供应商无关的业务事实；Driver 只用于标识当前投递实现，方便追踪。
	return &Message{
		ID:             utils.NewUUID(),
		ClientMsgID:    input.ClientMsgID,
		TenantID:       auth.TenantID,
		SenderUserID:   auth.UserID,
		SenderUserName: auth.UserName,
		SenderHandle:   auth.Handle,
		SenderDid:      auth.Did,
		SenderPlatform: auth.Platform,
		Channel:        input.Channel,
		EventName:      input.EventName,
		Payload:        input.Payload,
		Status:         MessageStatusStored,
		Driver:         DefaultDriverName,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}
