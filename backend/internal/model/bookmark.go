package model

import "time"

// BookmarkCategory 书签分类
type BookmarkCategory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"type:varchar(100);not null;uniqueIndex" json:"name"`
	Color     string    `gorm:"type:varchar(20)" json:"color"`
	Icon      string    `gorm:"type:varchar(100)" json:"icon"`
	SortOrder int       `gorm:"type:int;default:0;index" json:"sort_order"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
}

// BookmarkItem 书签条目
type BookmarkItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CategoryID  uint      `gorm:"not null;index:idx_bookmark_item_category_sort" json:"category_id"`
	Title       string    `gorm:"type:varchar(255);not null" json:"title"`
	URL         string    `gorm:"type:varchar(1024);not null" json:"url"`
	Color       string    `gorm:"type:varchar(20)" json:"color"`
	Icon        string    `gorm:"type:varchar(100)" json:"icon"`
	Description string    `gorm:"type:varchar(500)" json:"description"`
	SortOrder   int       `gorm:"type:int;default:0;index:idx_bookmark_item_category_sort" json:"sort_order"`
	CreatedAt   time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
}

// CustomPreference 自定义偏好配置
type CustomPreference struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Module    string    `gorm:"type:varchar(50);not null;uniqueIndex:uk_custom_preference" json:"module"`
	PrefKey   string    `gorm:"type:varchar(100);not null;uniqueIndex:uk_custom_preference" json:"pref_key"`
	PrefValue string    `gorm:"type:json;not null" json:"pref_value"`
	UpdatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

// ReminderEvent 提醒事件
type ReminderEvent struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	ReminderType string     `gorm:"type:enum('daily_plan','daily_checkin','weekly_plan','weekly_report');not null" json:"reminder_type"`
	ScheduledAt  time.Time  `gorm:"type:datetime;not null;index" json:"scheduled_at"`
	Status       string     `gorm:"type:enum('pending','sent','failed');default:'pending';index" json:"status"`
	Payload      string     `gorm:"type:json" json:"payload"`
	SentAt       *time.Time `gorm:"type:datetime" json:"sent_at"`
	CreatedAt    time.Time  `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
}
