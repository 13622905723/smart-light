package global

import "go.uber.org/zap"

var (
	// G_pgdb   *gorm.DB      // pg数据库连接
	// G_pgsql  *sql.DB       // pg数据库连接
	// G_redis  *redis.Client // Redis数据库连接
	// G_casbin *casbin.Enforcer // Casbin权限管理
	G_logger *zap.Logger // 日志
)
