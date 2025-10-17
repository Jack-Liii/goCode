package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gocode/pkg/logger"
	"gocode/pkg/response"
)

// Recovery 恢复中间件，捕获panic
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录错误日志
				logger.GetLogger().Errorf("发生panic: %v", err)

				// 返回500错误
				c.JSON(http.StatusInternalServerError, response.Response{
					Code:    50201,
					Message: "服务器内部错误",
					Error:   "系统发生异常",
				})
				c.Abort()
			}
		}()

		c.Next()
	}
}
