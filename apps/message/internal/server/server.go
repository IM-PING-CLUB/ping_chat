package server

import (
	messageServer "ping_chat/apps/message/internal/server/message"
	"ping_chat/pkg/commands"
)

type server struct {
	messageServer messageServer.MessageServer
}

func NewServer(messageServer messageServer.MessageServer) commands.MainInstance {
	return &server{messageServer: messageServer}
}

func (s *server) Initialize() (err error) {
	return
}

func (s *server) RunLoop() {
	// RunLoop 会阻塞在 HTTP server 内，符合 commands.MainInstance 的生命周期约定。
	s.messageServer.Run()
}

func (s *server) Destroy() {
	// 进程退出前先 drain dispatcher buffer，尽量避免内存队列里的消息丢失。
	s.messageServer.Stop()
}
