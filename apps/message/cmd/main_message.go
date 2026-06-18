package main

import (
	"ping_chat/apps/message/dig"
	"ping_chat/apps/message/internal/config"
	"ping_chat/pkg/commands"
	"ping_chat/pkg/common/xredis"
)

func init() {
	conf := config.GetConfig()
	// message 服务复用 auth 的 Redis session token 来源；这里初始化后，handler 只关心业务流程。
	xredis.NewRedisClient(&conf.Redis)
}

func main() {
	dig.Invoke(func(srv commands.MainInstance) {
		commands.Run(srv)
	})
}
