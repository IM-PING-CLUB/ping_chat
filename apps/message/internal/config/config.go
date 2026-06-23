package config

import (
	"flag"
	"os"

	"github.com/spf13/cast"

	"ping_chat/pkg/common/xenv"
	"ping_chat/pkg/common/xlog"
	"ping_chat/pkg/conf"
	"ping_chat/pkg/utils"
)

type Config struct {
	Name      string        `yaml:"name"`
	ServerID  int           `yaml:"server_id"`
	Env       string        `yaml:"env"`
	Log       string        `yaml:"log"`
	Server    ServerConfig  `yaml:"server"`
	JWTSecret string        `yaml:"jwt_secret"`
	Redis     conf.Redis    `yaml:"redis"`
	Ably      conf.Ably     `yaml:"ably"`
	Postgres  conf.Postgres `yaml:"postgres"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

var (
	config = new(Config)
)

var (
	commonFile = flag.String("common", "./configs/common.yaml", "common config file")
	confFile   = flag.String("cfg", "./configs/message.yaml", "config file")
	serverID   = flag.Int("sid", 1, "server id")
	httpPort   = flag.Int("hp", 8080, "http server port")
)

func init() {
	flag.Parse()
	loadYamlIfExists(*commonFile, config)
	loadYamlIfExists(*confFile, config)

	// 默认值集中在这里处理，让本地和开发环境的配置文件保持简洁。
	config.ServerID = *serverID
	if config.Name == "" {
		config.Name = "message"
	}
	if config.Env == "" {
		config.Env = "prod"
	}
	xenv.SetEnv(config.Env)
	if config.Log == "" {
		config.Log = "./configs/logger.yaml"
	}
	if config.Server.Port == 0 {
		config.Server.Port = *httpPort
	}

	xlog.Shared(config.Log, config.Name+cast.ToString(config.ServerID))
}

func NewConfig() *Config {
	return config
}

func GetConfig() *Config {
	return config
}

func loadYamlIfExists(file string, out interface{}) {
	if file == "" {
		return
	}
	if _, err := os.Stat(file); err != nil {
		return
	}
	_ = utils.YamlToStruct(file, out)
}
