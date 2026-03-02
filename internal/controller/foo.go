package controller

import (
	"github.com/gin-gonic/gin"

	"gin-web-starter/component"
)

func Test(c *gin.Context) {
	resp := component.NewResponse()

	resp.Message("success").Code(200).JSON(c)
	return
}
