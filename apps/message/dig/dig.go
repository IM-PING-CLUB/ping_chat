package dig

import (
	"ping_chat/apps/message/internal/config"
	"ping_chat/apps/message/internal/server"
	messageServer "ping_chat/apps/message/internal/server/message"
	"ping_chat/apps/message/internal/service"
	"ping_chat/pkg/commands"
)

func Invoke(fn func(commands.MainInstance)) {
	cfg := config.NewConfig()
	messageService := service.NewMessageService(cfg)
	messageSrv := messageServer.NewMessageServer(cfg, messageService)

	fn(server.NewServer(messageSrv))
}
