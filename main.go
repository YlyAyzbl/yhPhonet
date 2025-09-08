package main

import (
	"b/api/gins"
	"b/core"
	"b/flags"
	"b/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"
)

func init() {
	flags.Parse()
	core.ReadConfig(flags.ConfigFile)
	core.InitLog()
}
func main() {

	/* 	err = sqlite.CreatUser("admins", "!123456")
	 */
	pass, _ := utils.HashPassword("ewR^u6BtiUD#vHY*")
	zap.L().Info("pass:", zap.String("pass", pass))
	r := gin.Default()
	gins.RouterInit(r)
	serAddr := core.Cfg.Server.Host + ":" + core.Cfg.Server.Port
	_ = r.Run(serAddr)
}
