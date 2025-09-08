package gins

import (
	"b/api/sqlite"
	"b/utils/ResponeResult"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

func updateConfig(c *gin.Context) {
	// 用户认证
	value, _ := c.Get("username")
	if value != "xingling" {
		c.JSON(200, ResponeResult.ErrorResult(gin.H{"error": "unauthorized"}))
		return
	}
	id, _ := strconv.Atoi(c.Query("id"))
	allows := c.Query("allows")
	err := sqlite.UpdateConfigByID(id, allows)
	if err != nil {
		c.JSON(200, ResponeResult.ErrorResult(err.Error()))
		return
	}
	c.JSON(200, ResponeResult.OkResult("操作成功"))
}

func getAllConfig(c *gin.Context) {
	// 用户认证
	value, _ := c.Get("username")
	if value != "xingling" {
		c.JSON(200, ResponeResult.ErrorResult(gin.H{"error": "unauthorized"}))
		return
	}
	pageStr := c.Query("page")
	sizeStr := c.Query("pageSize")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		// 处理错误，可能设置默认值或返回错误响应
		page = 1 // 默认值
	}

	size, err := strconv.Atoi(sizeStr)
	if err != nil {
		// 处理错误，可能设置默认值或返回错误响应
		size = 10 // 默认值
	}
	// 将字符串转换为整数
	data, total, err := sqlite.GetAllConfigs(page, size)
	fmt.Println("结果", data, size, page)
	if err != nil {
		c.JSON(200, ResponeResult.ErrorResult(gin.H{"error": err.Error()}))
		return
	}
	c.JSON(200, ResponeResult.OkResult(gin.H{"configs": data, "total": total}))
}
