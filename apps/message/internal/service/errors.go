package service

import "errors"

var (
	// 错误类型保持轻量，方便 HTTP 层映射响应码，同时避免 service 反向感知传输层细节。
	errJWTEmpty          = authError("jwt token is empty")
	errJWTMalformed      = authError("jwt token is malformed")
	errJWTAlgInvalid     = authError("jwt alg is invalid")
	errJWTSignature      = authError("jwt signature is invalid")
	errJWTExpired        = authError("jwt token is expired")
	errJWTExpNotFound    = authError("jwt exp is missing")
	errDidRequired       = authError("did is required")
	errTokenNotInRedis   = authError("token does not exist in redis")
	errTokenRedisInvalid = authError("token does not match redis")

	errMessagesEmpty = badRequestError("messages is empty")
	errChannelEmpty  = badRequestError("message channel is empty")
	errEventEmpty    = badRequestError("message event_name is empty")
	errPayloadEmpty  = badRequestError("message payload is empty")

	errMessageNotFound   = errors.New("message not found")
	errDispatcherStopped = errors.New("dispatcher stopped")
)

type authError string

func (e authError) Error() string {
	return string(e)
}

type badRequestError string

func (e badRequestError) Error() string {
	return string(e)
}

func IsAuthError(err error) bool {
	var target authError
	return errors.As(err, &target)
}

func IsBadRequestError(err error) bool {
	var target badRequestError
	return errors.As(err, &target)
}
