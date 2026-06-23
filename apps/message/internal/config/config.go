package config

import (
	"flag"

	"github.com/spf13/cast"

	"ping_chat/pkg/common/xlog"
	"ping_chat/pkg/conf"
	"ping_chat/pkg/utils"
)

type Config struct {
	Name       string           `yaml:"name"`
	ServerID   int              `yaml:"server_id"`
	Log        string           `yaml:"log"`
	Server     ServerConfig     `yaml:"server"`
	JWTSecret  string           `yaml:"jwt_secret"`
	Redis      conf.Redis       `yaml:"redis"`
	Ably       conf.Ably        `yaml:"ably"`
	Postgres   conf.Postgres    `yaml:"postgres"`
	Dispatcher DispatcherConfig `yaml:"dispatcher"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type DispatcherConfig struct {
	FlushIntervalMS int `yaml:"flush_interval_ms"`
	MaxBatchSize    int `yaml:"max_batch_size"`
	QueueSize       int `yaml:"queue_size"`
}

var (
	config = new(Config)
)

var (
	confFile = flag.String("cfg", "./configs/message.yaml", "config file")
	serverID = flag.Int("sid", 1, "server id")
	httpPort = flag.Int("hp", 8080, "http server port")
)

func init() {
	flag.Parse()
	utils.YamlToStruct(*confFile, config)

	// 默认值集中在这里处理，让本地和开发环境的配置文件保持简洁。
	config.ServerID = *serverID
	if config.Name == "" {
		config.Name = "message"
	}
	if config.Log == "" {
		config.Log = "./configs/logger.yaml"
	}
	if config.Server.Port == 0 {
		config.Server.Port = *httpPort
	}
	if config.Dispatcher.FlushIntervalMS <= 0 {
		config.Dispatcher.FlushIntervalMS = 300
	}
	if config.Dispatcher.MaxBatchSize <= 0 {
		config.Dispatcher.MaxBatchSize = 100
	}
	if config.Dispatcher.QueueSize <= 0 {
		config.Dispatcher.QueueSize = 4096
	}

	xlog.Shared(config.Log, config.Name+cast.ToString(config.ServerID))
}

func NewConfig() *Config {
	return config
}

func GetConfig() *Config {
	return config
}
