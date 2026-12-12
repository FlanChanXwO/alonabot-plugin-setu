package fortune

import (
	"context"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const initialFortuneMigration uint32 = 1

// DailyIdentity 标识某个适配器实例、会话和用户在指定日期的运势。
type DailyIdentity struct {
	Instance string `gorm:"primaryKey"`
	Session  string `gorm:"primaryKey"`
	User     string `gorm:"primaryKey"`
	Date     string `gorm:"primaryKey"`
}

type selectedText struct {
	Description string
	Tip         string
}

type dailyFortune struct {
	DailyIdentity `gorm:"embedded"`
	Stars         int
	DisplayName   string
	Adult         bool
	Image         []byte
	MIME          string
	RandomTheme   string
	Texts         map[string]selectedText `gorm:"serializer:json"`
}

// UserIdentity 标识跨会话共享偏好的实例用户。
type UserIdentity struct {
	Instance string `gorm:"primaryKey"`
	User     string `gorm:"primaryKey"`
}

type preference struct {
	UserIdentity `gorm:"embedded"`
	Theme        string
	Tags         []string `gorm:"serializer:json"`
	// TagsSet 区分显式清空标签与沿用会话标签。
	TagsSet bool
}

// registerStorage 登记首次建表迁移，由 SDK 管理数据库与迁移账本。
func registerStorage(plugin *sdk.Plugin) {
	gormdb.Migrations(plugin, []gormdb.Migration{{ID: initialFortuneMigration, Up: createFortuneTables}})
}

// createFortuneTables 在迁移事务内创建每日结果和个人偏好表。
func createFortuneTables(ctx context.Context, tx *gorm.DB) error {
	if err := tx.WithContext(ctx).Migrator().CreateTable(&dailyFortune{}); err != nil {
		return fmt.Errorf("create daily fortunes: %w", err)
	}
	if err := tx.WithContext(ctx).Migrator().CreateTable(&preference{}); err != nil {
		return fmt.Errorf("create fortune preferences: %w", err)
	}
	return nil
}

// readFortune 读取当前会话、用户与日期的固定结果，区分首次查看和数据库失败。
func readFortune(ctx context.Context, key DailyIdentity) (dailyFortune, bool, error) {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return dailyFortune{}, false, err
	}
	var record dailyFortune
	result := db.WithContext(ctx).Where(key).Limit(1).Find(&record)
	if result.Error != nil {
		return record, false, fmt.Errorf("read daily fortune: %w", result.Error)
	}
	return record, result.RowsAffected == 1, nil
}

// saveFortune 保存已经抽取的结果和配图，包含零星级和清空配图的修改。
func saveFortune(ctx context.Context, record *dailyFortune) error {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return err
	}
	if err = db.WithContext(ctx).Save(record).Error; err != nil {
		return fmt.Errorf("save daily fortune: %w", err)
	}
	return nil
}

// readPreference 读取同一适配器实例中跨会话共享的个人偏好。
func readPreference(ctx context.Context, key UserIdentity) (preference, error) {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return preference{}, err
	}
	var record preference
	result := db.WithContext(ctx).Where(key).Limit(1).Find(&record)
	if result.Error != nil {
		return record, fmt.Errorf("read fortune preference: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		record.UserIdentity = key
	}
	return record, nil
}

// savePreference 原子保存个人偏好；标签变化同时释放该用户所有会话的配图。
func savePreference(ctx context.Context, record *preference, resetImages bool) error {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(record).Error; err != nil {
			return fmt.Errorf("save fortune preference: %w", err)
		}
		if resetImages {
			update := tx.Model(&dailyFortune{}).Where(DailyIdentity{Instance: record.Instance, User: record.User}).Updates(map[string]any{"image": nil, "mime": ""})
			if update.Error != nil {
				return fmt.Errorf("release fortune images after preference change: %w", update.Error)
			}
		}
		return nil
	})
}

// deleteFortunes 清理今天指定用户、会话或全局的结果，返回实际删除数量。
func deleteFortunes(ctx context.Context, key DailyIdentity) (int64, error) {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return 0, err
	}
	result := db.WithContext(ctx).Where(key).Delete(&dailyFortune{})
	return result.RowsAffected, result.Error
}

// createFortune 首次插入每日结果，唯一主键保留并发调用已经创建的记录。
func createFortune(ctx context.Context, record *dailyFortune) error {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return err
	}
	if err = db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(record).Error; err != nil {
		return fmt.Errorf("create daily fortune: %w", err)
	}
	return db.WithContext(ctx).Where(record.DailyIdentity).Take(record).Error
}
