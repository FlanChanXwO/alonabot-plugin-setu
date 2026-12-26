package store

import (
	"context"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
)

// FortuneKey 标识某个适配器实例、会话和用户在指定日期的运势。
type FortuneKey struct {
	Instance string `gorm:"primaryKey"`
	Session  string `gorm:"primaryKey"`
	User     string `gorm:"primaryKey"`
	Date     string `gorm:"primaryKey"`
}

// FortuneText 是某个主题已抽取的运势文案。
type FortuneText struct {
	Description string
	Tip         string
}

// DailyFortune 是当天固定的运势结果。
// Image 为空表示尚未取图，RandomTheme 为空表示当天还没有随机过主题，Texts 以主题名为键。
type DailyFortune struct {
	FortuneKey  `gorm:"embedded"`
	Stars       int
	DisplayName string
	Adult       bool
	Image       []byte
	RandomTheme string
	Texts       map[string]FortuneText `gorm:"serializer:json"`
}

// Fortune 读取 key 对应的运势，不存在时第二个返回值为 false。
func Fortune(ctx context.Context, key FortuneKey) (DailyFortune, bool, error) {
	var record DailyFortune
	db, err := gormdb.Open(ctx)
	if err != nil {
		return record, false, err
	}
	result := db.WithContext(ctx).Where(key).Limit(1).Find(&record)
	if result.Error != nil {
		return record, false, fmt.Errorf("read daily fortune: %w", result.Error)
	}
	return record, result.RowsAffected == 1, nil
}

// SaveFortune 写入整条运势，已存在时覆盖。
func SaveFortune(ctx context.Context, record *DailyFortune) error {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return err
	}
	if err = db.WithContext(ctx).Save(record).Error; err != nil {
		return fmt.Errorf("save daily fortune: %w", err)
	}
	return nil
}

// DeleteFortunes 删除与 filter 非空字段全部匹配的运势，返回删除数量。
// filter 全部为空时由 GORM 拒绝执行。
func DeleteFortunes(ctx context.Context, filter FortuneKey) (int64, error) {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return 0, err
	}
	result := db.WithContext(ctx).Where(filter).Delete(&DailyFortune{})
	if result.Error != nil {
		return 0, fmt.Errorf("delete daily fortunes: %w", result.Error)
	}
	return result.RowsAffected, nil
}
