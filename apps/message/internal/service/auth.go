package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"ping_chat/pkg/common/xredis"
)

type Authenticator interface {
	Authenticate(ctx context.Context, jwtToken string) (*AuthPayload, error)
}

type authenticator struct {
	secret string
}

func NewAuthenticator(secret string) Authenticator {
	return &authenticator{secret: secret}
}

func (a *authenticator) Authenticate(ctx context.Context, jwtToken string) (*AuthPayload, error) {
	// JWT 校验只能证明 token 是我们签发且未过期；下面的 Redis 等值校验才证明 session 仍有效。
	payload, err := ParseAndVerifyJWT(jwtToken, a.secret)
	if err != nil {
		return nil, err
	}
	// 当前服务只接受设备级 token，因为登出和踢设备语义都依赖设备级 Redis key。
	if payload.Did == "" {
		return nil, errDidRequired
	}

	// token 必须逐字节完全一致；已登出或被新设备 session 替换的合法 JWT 必须在这里拒绝。
	key := fmt.Sprintf("user:device:token:%d:%s", payload.UserID, payload.Did)
	redisToken, err := xredis.Get(key)
	if err != nil {
		return nil, err
	}
	if redisToken == "" {
		return nil, errTokenNotInRedis
	}
	if redisToken != jwtToken {
		return nil, errTokenRedisInvalid
	}
	return payload, nil
}

func TokenFromHeader(ctx *gin.Context) string {
	// 现有客户端使用 Bear_token；Authorization 作为标准 bearer 客户端的兼容兜底。
	token := strings.TrimSpace(ctx.GetHeader("Bear_token"))
	if token != "" {
		return token
	}

	token = strings.TrimSpace(ctx.GetHeader("Authorization"))
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		return strings.TrimSpace(token[7:])
	}
	return token
}
