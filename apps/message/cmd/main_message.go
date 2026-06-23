package main

import (
	"ping_chat/apps/message/dig"
	"ping_chat/apps/message/internal/config"
	"ping_chat/pkg/commands"
	"ping_chat/pkg/common/xredis"
)

func init() {
	conf := config.GetConfig()
	xredis.NewRedisClient(&conf.Redis)
}

func main() {
	dig.Invoke(func(srv commands.MainInstance) {
		commands.Run(srv)
	})
}
