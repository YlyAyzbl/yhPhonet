package gins

import (
	"b/api/sqlite"
	"b/utils/ResponeResult"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetLogs 获取日志列表
func GetLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	logs, total, err := sqlite.GetAllLogs(page, pageSize)
	if err != nil {
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}

	c.JSON(200, ResponeResult.OkResult(gin.H{
		"list":  logs,
		"total": total,
		"page":  page,
	}))
}

// GetLogsByXLH 根据XLH获取日志记录
func GetLogsByXLH(c *gin.Context) {
	xlh := c.Query("xlh")
	if xlh == "" {
		c.JSON(400, ResponeResult.ErrorResult("xlh不能为空"))
		return
	}

	logs, err := sqlite.GetLogsByXLH(xlh)
	if err != nil {
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}

	c.JSON(200, ResponeResult.OkResult(gin.H{
		"logs": logs,
		"xlh":  xlh,
	}))
}
