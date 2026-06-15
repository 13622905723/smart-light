package models

import (
	"gitee.com/czwd_1/smart-light/internal/pkg/gmodel"
)

// User 用户模型
type User struct {
	gmodel.GModel `gorm:"embedded"`

	Name     string `gorm:"column:name;comment:用户名"`
	Account  string `gorm:"column:account;comment:账号"`
	Password string `gorm:"column:password;comment:密码"`
	Status   int8   `gorm:"column:status;comment:状态 1-正常 2-禁用"`
}

func (User) TableName() string {
	return "users"
}

// UserStatus 用户状态
const (
	UserStatusNormal   int8 = 1 // 用户状态-正常
	UserStatusDisabled int8 = 2 // 用户状态-禁用
)

// GetStatusText 获取用户状态文本描述
func (u User) GetStatusText() string {
	switch u.Status {
	case UserStatusNormal:
		return "正常"
	case UserStatusDisabled:
		return "禁用"
	default:
		return "未知"
	}
}
