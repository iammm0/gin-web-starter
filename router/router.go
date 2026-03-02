package router

import (
	"github.com/gin-gonic/gin"

	. "gin-web-starter/internal/controller"
)

// InitRouter 初始化所有路由
func InitRouter(router *gin.Engine) {
	router.GET("/", Test)
}
