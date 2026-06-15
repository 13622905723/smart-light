package initialize

import (
	"gitee.com/czwd_1/smart-light/internal/config"
	"gitee.com/czwd_1/smart-light/internal/pkg/global"
	"gitee.com/czwd_1/smart-light/internal/pkg/logger"
)

func Initialize(env string) error {
	var err error
	// 读取配置文件
	if err = config.SetupSetting(env); err != nil {
		return err
	}

	// // Postgresql数据库连接
	// if config.DatabaseSetting.Enable {
	// 	db, sql, err := initial.ConnectPostgresql(
	// 		config.DatabaseSetting.Host,
	// 		config.DatabaseSetting.Port,
	// 		config.DatabaseSetting.User,
	// 		config.DatabaseSetting.Password,
	// 		config.DatabaseSetting.Database)
	// 	if err != nil {
	// 		return err
	// 	}
	// 	global.G_PGdb = db
	// 	global.G_PGsql = sql

	// }
	// // Redis数据库连接
	// if config.RedisSetting.Enable {
	// 	rdb, err := initial.ConnectRedis(
	// 		config.RedisSetting.Addr,
	// 		config.RedisSetting.Password,
	// 		config.RedisSetting.Db)
	// 	if err != nil {
	// 		return err
	// 	}
	// 	global.G_Redis = rdb
	// }

	// // 设置Gin日志文件
	// if config.WebSetting.Log.Enable {
	// 	path := config.WebSetting.Log.Path
	// 	maxSize := config.WebSetting.Log.MaxSize
	// 	maxBackups := config.WebSetting.Log.MaxBackups
	// 	maxAge := config.WebSetting.Log.MaxAge
	// 	compress := config.WebSetting.Log.Compress
	// 	logFile := &lumberjack.Logger{
	// 		Filename:   path,       // 日志文件路径
	// 		MaxSize:    maxSize,    // 单个日志文件最大尺寸(MB)
	// 		MaxBackups: maxBackups, // 保留旧文件个数，0 表示不限
	// 		MaxAge:     maxAge,     // 保留天数
	// 		Compress:   compress,   // 启用压缩旧日志
	// 	}

	// 	gin.DefaultWriter = io.MultiWriter(logFile)
	// }

	// 初始化日志
	if config.LogSetting.Enable {
		//
		logger, err := logger.InitZap(
			false,
			config.LogSetting.Path,
			config.LogSetting.MaxSize,
			config.LogSetting.MaxBackups,
			config.LogSetting.MaxAge,
			config.LogSetting.Compress,
		)
		if err != nil {
			return err
		}
		global.G_logger = logger
	}

	// // 初始化Casbin
	// if config.CasbinSetting.Enable {
	// 	err := initial.InitCasbin(config.CasbinSetting.ModelFile)
	// 	if err != nil {
	// 		return err
	// 	}
	// }

	return nil
}
