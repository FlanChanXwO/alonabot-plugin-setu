package store

import (
	"context"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"gorm.io/gorm"
)

// UserKey 标识适配器实例中的用户，同一用户的偏好在各会话之间共享。
type UserKey struct {
	Instance string `gorm:"primaryKey"`
	User     string `gorm:"primaryKey"`
}

// Preference 是用户的运势偏好。Theme 为空表示沿用会话配置。
type Preference struct {
	UserKey `gorm:"embedded"`
	Theme   string
	Tags    []string `gorm:"serializer:json"`
	// TagsSet 区分用户清空标签与沿用会话标签。
	TagsSet bool
}

// UserPreference 读取用户的偏好，没有保存过时返回只含 key 的零值。
func UserPreference(ctx context.Context, key UserKey) (Preference, error) {
	record := Preference{UserKey: key}
	db, err := gormdb.Open(ctx)
	if err != nil {
		return record, err
	}
	if err = db.WithContext(ctx).Where(key).Limit(1).Find(&record).Error; err != nil {
		return record, fmt.Errorf("read fortune preference: %w", err)
	}
	return record, nil
}

// SavePreference 保存用户偏好。
func SavePreference(ctx context.Context, record *Preference) error {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return err
	}
	return savePreference(db.WithContext(ctx), record)
}

// SaveTags 保存用户偏好，并在同一事务里清除该用户所有运势的配图，下次查看时按新标签取图。
func SaveTags(ctx context.Context, record *Preference) error {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := savePreference(tx, record); err != nil {
			return err
		}
		owner := FortuneKey{Instance: record.Instance, User: record.User}
		if err := tx.Model(&DailyFortune{}).Where(owner).Update("image", nil).Error; err != nil {
			return fmt.Errorf("release fortune images after tag change: %w", err)
		}
		return nil
	})
}

// savePreference 在给定连接或事务中写入整条偏好。
func savePreference(db *gorm.DB, record *Preference) error {
	if err := db.Save(record).Error; err != nil {
		return fmt.Errorf("save fortune preference: %w", err)
	}
	return nil
}
