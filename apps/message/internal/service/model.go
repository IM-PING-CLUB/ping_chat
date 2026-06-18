package service

import "time"

const (
	// 当前状态机：
	// stored -> queued -> pushing -> pushed
	//                         \-> failed
	// pushed 只表示 driver 接受了发布请求；当前还没有 webhook 确认，所以它不是客户端送达回执。
	MessageStatusStored  = "stored"
	MessageStatusQueued  = "queued"
	MessageStatusPushing = "pushing"
	MessageStatusPushed  = "pushed"
	MessageStatusFailed  = "failed"

	DefaultDriverName = "ably"
)

type Message struct {
	// Message 保持与供应商无关；Ably 相关细节只放在 driver 层，方便后续替换投递方式。
	ID             string      `json:"id"`
	ClientMsgID    string      `json:"client_msg_id,omitempty"`
	TenantID       int64       `json:"tenant_id"`
	SenderUserID   int64       `json:"sender_user_id"`
	SenderUserName string      `json:"sender_user_name"`
	SenderHandle   string      `json:"sender_handle"`
	SenderDid      string      `json:"sender_did"`
	SenderPlatform int32       `json:"sender_platform"`
	Channel        string      `json:"channel"`
	EventName      string      `json:"event_name"`
	Payload        interface{} `json:"payload"`
	Status         string      `json:"status"`
	Driver         string      `json:"driver"`
	DriverMsgID    string      `json:"driver_msg_id,omitempty"`
	FailReason     string      `json:"fail_reason,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
	QueuedAt       *time.Time  `json:"queued_at,omitempty"`
	PushedAt       *time.Time  `json:"pushed_at,omitempty"`
	FailedAt       *time.Time  `json:"failed_at,omitempty"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type MessageInput struct {
	// ClientMsgID 现在是可选字段；等内存存储替换为持久化存储后，它会是天然的幂等键。
	ClientMsgID string      `json:"client_msg_id"`
	Channel     string      `json:"channel"`
	EventName   string      `json:"event_name"`
	Payload     interface{} `json:"payload"`
}

type MessageAck struct {
	MessageID   string `json:"message_id"`
	ClientMsgID string `json:"client_msg_id,omitempty"`
	Status      string `json:"status"`
}

type SendInput struct {
	JWTToken string
	Message  MessageInput
}

type BatchSendInput struct {
	JWTToken string
	Messages []MessageInput
}

type SendResp struct {
	Messages []MessageAck `json:"messages"`
}
