// Package store 保存每日运势和个人偏好，负责表结构、事务与迁移，不包含业务规则。
package store

import (
	"context"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"gorm.io/gorm"
)

// Migrations 创建运势数据表，由根包登记。
// 正式发布后不要修改已有的迁移，表结构变化时在末尾追加新的 ID。
var Migrations = []gormdb.Migration{{ID: 1, Up: createFortuneTables}}

// createFortuneTables 在迁移事务内创建每日结果和个人偏好表。
func createFortuneTables(ctx context.Context, tx *gorm.DB) error {
	if err := tx.WithContext(ctx).Migrator().CreateTable(&DailyFortune{}, &Preference{}); err != nil {
		return fmt.Errorf("create fortune tables: %w", err)
	}
	return nil
}
