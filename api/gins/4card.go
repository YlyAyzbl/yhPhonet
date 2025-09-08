package gins

import (
	"b/api/sqlite"
	"b/utils/ResponeResult"

	"github.com/gin-gonic/gin"
)

func get4cards(c *gin.Context) {
	devices, _ := sqlite.GetTotalRzCount()
	tickets, _ := sqlite.GetTotalUploadsCount()
	dbSize, _ := sqlite.GetDatabaseSizeInMB()
	c.JSON(200, ResponeResult.OkResult(gin.H{
		"dbSize":  dbSize,
		"tickets": tickets,
		"devices": devices,
	}))
}
