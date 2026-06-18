package message

import (
	"github.com/gin-gonic/gin"

	"ping_chat/apps/message/internal/service"
	"ping_chat/pkg/xhttp"
)

const (
	codeBadRequest   int32 = 400
	codeUnauthorized int32 = 401
	codeServerError  int32 = 500
)

type SendReq struct {
	ClientMsgID string      `json:"client_msg_id"`
	Channel     string      `json:"channel"`
	EventName   string      `json:"event_name"`
	Payload     interface{} `json:"payload"`
}

type BatchSendReq struct {
	Messages []service.MessageInput `json:"messages"`
}

func (s *messageServer) Send(ctx *gin.Context) {
	var req SendReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		xhttp.Error(ctx, codeBadRequest, err.Error())
		return
	}

	// Bear_token 必须原样传给 service，因为 Redis 会做 token 完全相等校验。
	resp, err := s.messageService.Send(ctx.Request.Context(), service.SendInput{
		JWTToken: service.TokenFromHeader(ctx),
		Message: service.MessageInput{
			ClientMsgID: req.ClientMsgID,
			Channel:     req.Channel,
			EventName:   req.EventName,
			Payload:     req.Payload,
		},
	})
	if err != nil {
		writeError(ctx, err)
		return
	}
	xhttp.Success(ctx, resp)
}

func (s *messageServer) BatchSend(ctx *gin.Context) {
	var req BatchSendReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		xhttp.Error(ctx, codeBadRequest, err.Error())
		return
	}

	// 批量发送只做一次鉴权，但每个 payload 都会生成独立的 message。
	resp, err := s.messageService.BatchSend(ctx.Request.Context(), service.BatchSendInput{
		JWTToken: service.TokenFromHeader(ctx),
		Messages: req.Messages,
	})
	if err != nil {
		writeError(ctx, err)
		return
	}
	xhttp.Success(ctx, resp)
}

func writeError(ctx *gin.Context, err error) {
	switch {
	case service.IsAuthError(err):
		xhttp.Error(ctx, codeUnauthorized, err.Error())
	case service.IsBadRequestError(err):
		xhttp.Error(ctx, codeBadRequest, err.Error())
	default:
		xhttp.Error(ctx, codeServerError, err.Error())
	}
}
