package main

import (
	"gitee.com/czwd_1/smart-light/internal/config"
	"gitee.com/czwd_1/smart-light/internal/initialize"
	"gitee.com/czwd_1/smart-light/internal/routers"
	"github.com/gin-gonic/gin"
)

// @title 智能灯API文档
// @version 0.0.1版本
// @description 智能灯API文档。<br/><br/> <b>注意：开发和生产环境不支持调用测试，只查看文档。</b>
// @host 127.0.0.1:4873
// @BasePath /
func main() {
	if err := initialize.Initialize("dev"); err != nil {
		panic(err)
	}

	// gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	routers.Router(r)
	r.Run(config.WebSetting.Host + ":" + config.WebSetting.Port)
}
