package cache

import (
	"ping_chat/pkg/common/xredis"
	"ping_chat/pkg/constant"
)

type AuthCache interface {
	GetUserDeviceToken(userId, deviceId string) (token string, err error)
	GetUserToken(userId string) (token string, err error)
	GetUserProxyToken(userId string) (token string, err error)
}

type authCache struct {
}

func NewAuthCache() AuthCache {
	return &authCache{}
}

func (c *authCache) GetUserDeviceToken(userId, deviceId string) (token string, err error) {
	var (
		key = constant.RK_SYNC_USER_DEVICE_TOKEN + userId + ":" + deviceId
	)
	token, err = xredis.Get(key)
	return
}

func (c *authCache) GetUserToken(userId string) (token string, err error) {
	var (
		key = constant.RK_SYNC_USER_TOKEN + userId
	)
	token, err = xredis.Get(key)
	return
}

func (c *authCache) GetUserProxyToken(userId string) (token string, err error) {
	var (
		key = constant.RK_SYNC_USER_PROXY_TOKEN + userId
	)
	token, err = xredis.Get(key)
	return
}
