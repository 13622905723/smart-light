package gmodel

import (
	"time"

	"gorm.io/gorm"
)

// Model 基础模型
type GModel struct {
	ID        uint64         `json:"id" gorm:"primarykey"`             // 主键ID
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"` // 创建时间
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"` // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`                   // 删除时间
}
