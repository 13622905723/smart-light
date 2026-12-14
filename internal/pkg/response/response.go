package response

import (
	"net/http"

	"gitee.com/czwd_1/smart-light/internal/ecode"
	"github.com/gin-gonic/gin"
)

// 统一响应集
type Result struct {
	Code    int    `json:"code" example:"0"`
	Message string `json:"message" example:"请求成功"`
	Data    any    `json:"data"`
}

func Failed(c *gin.Context, msg string, data any) {
	c.JSON(http.StatusOK, Result{ecode.Failed.Code, msg, data})
}

func FailedWithCode(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Result{code, msg, nil})
}

func Error(c *gin.Context) {
	e := ecode.InternalError
	c.JSON(http.StatusOK, Result{e.Code, e.Message, nil})
}

func Success(c *gin.Context, data any) {
	e := ecode.Success
	c.JSON(http.StatusOK, Result{e.Code, e.Message, data})
}
