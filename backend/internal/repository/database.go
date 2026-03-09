package repository

import (
	"fmt"
	"log"
	"workhelper/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// InitDatabase 初始化数据库连接
func InitDatabase(cfg *model.DatabaseConfig) error {
	dsn := cfg.DSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	DB = db
	log.Println("Database connected successfully")
	return nil
}

// AutoMigrate 自动迁移数据库表
func AutoMigrate() error {
	return DB.AutoMigrate(
		&model.TodoPlan{},
		&model.TodoPlanMeta{},
		&model.TodoCheckin{},
		&model.DailyReport{},
		&model.WeeklyReport{},
		&model.MeetingNote{},
		&model.MeetingAttendee{},
		&model.BookmarkCategory{},
		&model.BookmarkItem{},
		&model.CustomPreference{},
		&model.ReminderEvent{},
		&model.ChatCapture{},
	)
}
