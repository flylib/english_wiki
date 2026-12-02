package service

import (
	"gorm.io/gorm"

	"go-admin/app/wiki/models"
)

// Migrate 自动建表并幂等注入种子数据(等级体系 + 初始分类/条目)
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.WikiCategory{},
		&models.WikiEntry{},
		&models.LevelSystem{},
		&models.Level{},
		&models.WikiCard{},
		&models.WikiQuestion{},
		&models.WikiMedia{},
		&models.WikiMember{},
		&models.WikiSmsCode{},
		&models.WikiProgress{},
		&models.WikiQuizAttempt{},
		&models.WikiAsk{},
		&models.WikiReview{},
		&models.WikiWord{},
		&models.WikiWordProgress{},
	); err != nil {
		return err
	}
	if err := seedLevels(db); err != nil {
		return err
	}
	// 放在 seedContent 前面:seedContent 失败会整体回滚并提前返回,不能连带影响这里
	if err := ensureGradLevel(db); err != nil {
		return err
	}
	return seedContent(db)
}
