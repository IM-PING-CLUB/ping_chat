package message

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ping_chat/apps/message/internal/config"
	"ping_chat/apps/message/internal/service"
	"ping_chat/pkg/xhttp"
)

type MessageServer interface {
	Run()
	Stop()
}

type messageServer struct {
	cfg            *config.Config
	messageService service.MessageService
	httpServer     *http.Server
}

func NewMessageServer(cfg *config.Config, messageService service.MessageService) MessageServer {
	return &messageServer{cfg: cfg, messageService: messageService}
}

func (s *messageServer) Run() {
	engine := gin.New()
	engine.Use(gin.Recovery())

	// 路由层只处理 HTTP 传输细节；鉴权、落库和派发都放在 service，方便后续替换成 gRPC/RPC。
	engine.GET("/health", s.Health)
	engine.POST("/message/send", s.Send)
	engine.POST("/message/batch_send", s.BatchSend)

	s.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.cfg.Server.Port),
		Handler: engine,
	}

	err := s.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}
}

func (s *messageServer) Stop() {
	// 先停止 service，确保队列里的消息在 HTTP 退出前完成 flush。
	s.messageService.Stop()
	if s.httpServer == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.httpServer.Shutdown(ctx)
}

func (s *messageServer) Health(ctx *gin.Context) {
	xhttp.Success(ctx, gin.H{"service": "message"})
}
