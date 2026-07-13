package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 统一响应码（业务码，不等同于 HTTP Status）
const (
	CodeOK           = 0
	CodeBadRequest   = 40000
	CodeUnauthorized = 40100
	CodeForbidden    = 40300
	CodeInternal     = 50000
)

// Resp 统一响应结构
type Resp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// OK 返回成功
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Resp{
		Code:    CodeOK,
		Message: "ok",
		Data:    data,
	})
}

// Fail 返回失败（HTTP 状态默认 200，便于小程序端统一处理；如你更偏好语义化 HTTP Status，可再调整）
func Fail(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Resp{
		Code:    code,
		Message: msg,
	})
}
