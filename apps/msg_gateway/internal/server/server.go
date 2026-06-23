package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	auth "ping_chat/apps/auth"
	"ping_chat/apps/msg_gateway/internal/config"
	"ping_chat/pkg/commands"
	"ping_chat/pkg/common/xenv"
	"ping_chat/pkg/xhttp"
)

type server struct {
	cfg        *config.Config
	httpServer *http.Server
	verifier   *auth.Verifier
}

func NewServer(cfg *config.Config) commands.MainInstance {
	return &server{cfg: cfg, verifier: auth.NewVerifier(cfg.JWTSecret)}
}

func (s *server) Initialize() (err error) {
	return
}

func (s *server) RunLoop() {
	setGinMode()
	engine := gin.New()
	// 判断运行环境 是否开启日志记录
	if !xenv.IsProd() {
		engine.Use(gin.Recovery())
	}

	engine.GET("/health", s.Health)
	msg := engine.Group("/msg")
	msg.Use(s.verifier.Middleware())
	msg.POST("/ack", s.Ack)
	msg.POST("/send", s.Send)

	s.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.cfg.Server.Port),
		Handler: engine,
	}
	err := s.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}
}

func (s *server) Destroy() {
	if s.httpServer == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.httpServer.Shutdown(ctx)
}

func (s *server) Health(ctx *gin.Context) {
	xhttp.Success(ctx, gin.H{"service": "msg_gateway"})
}

func setGinMode() {
	if xenv.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}
}
