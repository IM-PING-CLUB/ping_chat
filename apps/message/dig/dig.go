package dig

import (
	"log"

	"ping_chat/apps/message/internal/config"
	"ping_chat/apps/message/internal/server"
	messageServer "ping_chat/apps/message/internal/server/message"
	"ping_chat/apps/message/internal/service"
	"ping_chat/pkg/commands"
)

func Invoke(fn func(commands.MainInstance)) {
	cfg := config.NewConfig()

	// Ably 只藏在 MessageDriver 后面，后续替换推送供应商时不影响 message 业务模型。
	driver, err := service.NewAblyDriver(&cfg.Ably)
	if err != nil {
		log.Panic(err)
	}

	store := service.NewMemoryMessageStore()
	auth := service.NewAuthenticator(cfg.JWTSecret)
	// dispatcher 负责 300ms 的 channel 聚合窗口；HTTP 请求只入队并返回 queued ack。
	dispatcher := service.NewDispatcher(store, driver, cfg.Dispatcher)
	messageService := service.NewMessageService(cfg, auth, store, dispatcher)
	messageSrv := messageServer.NewMessageServer(cfg, messageService)

	fn(server.NewServer(messageSrv))
}
