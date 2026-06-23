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
	"ping_chat/pkg/common/xenv"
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
	setGinMode()
	engine := gin.New()
	if !xenv.IsProd() {
		engine.Use(gin.Logger())
		engine.Use(gin.Recovery())
	}

	// message 模块暂时只保留 Ably 同步占位接口，外部入口由 msg_gateway 承担。
	engine.GET("/health", s.Health)
	engine.POST("/message/ably/sync", s.SyncAbly)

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

func (s *messageServer) SyncAbly(ctx *gin.Context) {
	xhttp.Success(ctx, gin.H{"status": "placeholder"})
}

func setGinMode() {
	if xenv.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
}
