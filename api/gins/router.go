package gins

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RouterInit(r *gin.Engine) {
	// 设置静态文件路径
	// 静态文件路由
	fs := http.Dir("./static/assets")
	r.StaticFS("/assets", fs)
	r.NoRoute(func(c *gin.Context) {
		// 返回前端打包后的index.html文件
		c.File("static/index.html")
	})
	// 前端展示相关
	r.GET("/api/get4cards", authMiddleware(), get4cards)

	r.POST("/api/upload", authMiddleware(), UploadHandler)
	// uuid相关
	r.GET("/api/listDevices", authMiddleware(), listDevices)
	r.GET("/api/getUploads", authMiddleware(), GetUploads)
	r.GET("/api/getHlx", authMiddleware(), GetUploadByXLH)
	r.POST("/api/addDevice", authMiddleware(), addDevice)
	r.GET("/api/delDevice", authMiddleware(), deleteDevice)
	r.POST("/legacyActivation.php", activateServer)
	// 下载接口
	r.POST("/web/legacyActivation.php", downHandler)

	// 用户接口

	// 登录
	r.POST("/api/login", login)
	// 数据获取接口

	// 日志接口
	r.GET("/api/logs", authMiddleware(), GetLogs)

}
