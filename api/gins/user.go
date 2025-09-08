package gins

import (
	"b/api/sqlite"
	"b/utils/ResponeResult"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 删除用户
func delUser(c *gin.Context) {
	// 用户认证
	value, _ := c.Get("username")
	if value != "kadslsajfsajflasfj" {
		c.JSON(200, ResponeResult.OkResult(gin.H{"error": "unauthorized"}))
		return
	}
	id := c.Query("id")
	if id == "" || id == "2" {
		c.JSON(200, ResponeResult.OkResult(gin.H{"error": "id不能为空"}))
		return
	}
	err := sqlite.DelUser(id)
	if err != nil {
		c.JSON(200, ResponeResult.OkResult(gin.H{"error": err.Error()}))
		return
	}
	c.JSON(200, ResponeResult.OkResult(gin.H{"message": "删除成功"}))
}

// 获取所有用户
func getAllUsers(c *gin.Context) {
	// 用户认证
	value, _ := c.Get("username")
	if value != "sdljalkdjsalfjl" {
		c.JSON(200, ResponeResult.OkResult(gin.H{"error": "unauthorized"}))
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
	data, _, err := sqlite.GetAllUsers(page, size)
	fmt.Println("结果", data, size, page)
	if err != nil {
		c.JSON(200, ResponeResult.OkResult(gin.H{"error": err.Error()}))
		return
	}
	c.JSON(200, ResponeResult.OkResult(data))
}
