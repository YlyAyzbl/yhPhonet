package gins

import (
	"net/http"
	"strconv"

	"b/api/sqlite"

	"github.com/gin-gonic/gin"
)

// 添加设备
func addDevice(c *gin.Context) {
	uuid := c.Query("uuid")
	if uuid == "" {
		c.JSON(200, gin.H{
			"code": -1,
			"msg":  "设备UUID不能为空",
		})
		return
	}
	// 调用数据库操作创建设备记录
	if err := sqlite.CreateRz(uuid); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": -1,
			"msg":  err.Error(),
		})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "设备添加成功",
	})
}

// DeleteDevice 处理删除设备的请求
func deleteDevice(c *gin.Context) {
	uuid := c.Query("uuid")
	if uuid == "" {
		c.JSON(200, gin.H{
			"code": -1,
			"msg":  "设备UUID不能为空",
		})
		return
	}

	// 调用数据库删除操作
	err := sqlite.DeleteDevice(uuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": -1,
			"msg":  "删除设备失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "设备删除成功",
	})
}

// 获取设备列表
func listDevices(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 10
	}

	devices, total, err := sqlite.GetNonDeletedRzs(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": -1,
			"msg":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "获取成功",
		"data": gin.H{
			"list":      devices,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}
