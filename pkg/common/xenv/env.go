package xenv

import "strings"

const (
	EnvLocal = "local"
	EnvDev   = "dev"
	EnvUat   = "uat"
	EnvProd  = "prod"
)

var current = EnvProd

func SetEnv(env string) {
	env = strings.ToLower(strings.TrimSpace(env))
	switch env {
	case EnvLocal, EnvDev, EnvUat, EnvProd:
		current = env
	default:
		current = EnvProd
	}
}

func Env() string {
	return current
}

func IsProd() bool {
	return current == EnvProd
}

func IsDev() bool {
	return current == EnvDev
}

func IsLocal() bool {
	return current == EnvLocal
}

func IsUat() bool {
	return current == EnvUat
}
