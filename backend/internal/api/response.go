package api

import "github.com/gin-gonic/gin"

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code:    0,
		Message: "ok",
		Data:    data,
	})
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, code int, message string) {
	c.JSON(200, Response{
		Code:    code,
		Message: message,
	})
}

// BadRequest 400 错误
func BadRequest(c *gin.Context, message string) {
	ErrorResponse(c, 400, message)
}

// NotFound 404 错误
func NotFound(c *gin.Context, message string) {
	ErrorResponse(c, 404, message)
}

// InternalError 500 错误
func InternalError(c *gin.Context, message string) {
	ErrorResponse(c, 500, message)
}
