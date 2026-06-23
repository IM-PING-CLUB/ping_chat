package main

import (
	"ping_chat/apps/msg_gateway/internal/config"
	"ping_chat/apps/msg_gateway/internal/server"
	"ping_chat/pkg/commands"
	"ping_chat/pkg/common/xredis"
)

func init() {
	conf := config.GetConfig()
	xredis.NewRedisClient(&conf.Redis)
}

func main() {
	commands.Run(server.NewServer(config.GetConfig()))
}
