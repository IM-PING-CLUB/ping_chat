package xgin

import (
	"ping_chat/pkg/constant"
	"ping_chat/pkg/utils"
	"ping_chat/pkg/xhttp"

	"github.com/gin-gonic/gin"
)

func GetPlatform(ctx *gin.Context) (platform int32) {
	var (
		value  any
		exists bool
	)
	value, exists = ctx.Get(constant.USER_PLATFORM)
	if exists == false {
		xhttp.Error(ctx, xhttp.ERROR_CODE_HTTP_PLATFORM_DOESNOT_EXIST, constant.MSG_PLEASE_RETRY_LATER, xhttp.ERROR_HTTP_PLATFORM_DOESNOT_EXIST)
		return
	}
	platform, _ = utils.ToInt32(value)
	if platform == 0 {
		xhttp.Error(ctx, xhttp.ERROR_CODE_HTTP_PLATFORM_DOESNOT_EXIST, constant.MSG_PLEASE_RETRY_LATER, xhttp.ERROR_HTTP_PLATFORM_DOESNOT_EXIST)
		return
	}
	return
}
