package server

import (
	"time"

	"github.com/gin-gonic/gin"

	auth "ping_chat/apps/auth"
	"ping_chat/pkg/constant"
	"ping_chat/pkg/xhttp"
)

const (
	codeBadRequest int32 = 400
)

type AckReq struct {
	ConversationID string   `json:"conversation_id" binding:"required"`
	SessionType    string   `json:"session_type" binding:"required,oneof=direct group"`
	MessageIDs     []string `json:"message_ids" binding:"required,min=1"`
}

type SendReq struct {
	ConversationID string    `json:"conversation_id" binding:"required"`
	SessionType    string    `json:"session_type" binding:"required,oneof=direct group"`
	MessageID      string    `json:"message_id" binding:"required"`
	SenderID       string    `json:"sender_id" binding:"required"`
	ReceiverID     string    `json:"receiver_id" binding:"required"`
	MessageType    string    `json:"message_type" binding:"required"`
	Content        string    `json:"content" binding:"required"`
	Algorithm      string    `json:"algorithm" binding:"required"`
	IV             string    `json:"iv" binding:"required"`
	KeyID          string    `json:"key_id" binding:"required"`
	AuthTag        string    `json:"auth_tag" binding:"required"`
	Timestamp      time.Time `json:"timestamp" binding:"required"`
}

// ACK 消息确认前置
func (s *server) Ack(ctx *gin.Context) {
	var req AckReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		xhttp.Error(ctx, codeBadRequest, constant.MSG_PLEASE_RETRY_LATER, err.Error())
		return
	}
	payload, _ := auth.PayloadFromContext(ctx)
	xhttp.Success(ctx, gin.H{
		"status":          "accepted",
		"user_id":         payload.UserID,
		"conversation_id": req.ConversationID,
		"message_ids":     req.MessageIDs,
	})
}

// 消息发送前置
func (s *server) Send(ctx *gin.Context) {
	var req SendReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		xhttp.Error(ctx, codeBadRequest, constant.MSG_PLEASE_RETRY_LATER, err.Error())
		return
	}
	payload, _ := auth.PayloadFromContext(ctx)

	// TODO 按照不同的会话类型对消息进行鉴权处理
	switch req.SessionType {
	case constant.SessionTypeDirect:
		break
	case constant.SessionTypeGroup:
		break
	default:
		xhttp.Error(ctx, codeBadRequest, constant.MSG_PLEASE_RETRY_LATER, "invalid session type")
		return
	}

	xhttp.Success(ctx, gin.H{
		"status":          "accepted",
		"user_id":         payload.UserID,
		"conversation_id": req.ConversationID,
		"message_id":      req.MessageID,
	})
}
