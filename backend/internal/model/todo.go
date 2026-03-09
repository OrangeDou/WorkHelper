package model

import "time"

// TodoPlan TODO 计划表
type TodoPlan struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	PlanType    string         `gorm:"type:enum('daily','weekly');not null" json:"plan_type"`
	Title       string         `gorm:"type:varchar(255);not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	Status      string         `gorm:"type:enum('todo','doing','done','archived');default:'todo'" json:"status"`
	Priority    uint8          `gorm:"type:tinyint unsigned;default:3;check:priority >= 1 AND priority <= 5" json:"priority"`
	DueAt       *time.Time     `gorm:"type:datetime" json:"due_at"`
	Tags        string         `gorm:"type:json" json:"tags"`
	StartDate   time.Time      `gorm:"type:date;not null" json:"start_date"`
	EndDate     *time.Time     `gorm:"type:date" json:"end_date"`
	CreatedAt   time.Time      `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
}

// TodoPlanMeta TODO 扩展属性
type TodoPlanMeta struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PlanID    uint      `gorm:"not null;uniqueIndex:uk_todo_plan_meta" json:"plan_id"`
	MetaKey   string    `gorm:"type:varchar(100);not null;uniqueIndex:uk_todo_plan_meta" json:"meta_key"`
	MetaType  string    `gorm:"type:enum('text','number','date','select','multi_select','bool');not null" json:"meta_type"`
	MetaValue string    `gorm:"type:text" json:"meta_value"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
}

// TodoCheckin TODO 完成度打卡
type TodoCheckin struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	PlanID         uint      `gorm:"not null;uniqueIndex:uk_todo_checkin" json:"plan_id"`
	CheckinDate    time.Time `gorm:"type:date;not null;uniqueIndex:uk_todo_checkin" json:"checkin_date"`
	CompletionRate float64   `gorm:"type:decimal(5,2);default:0.00;check:completion_rate >= 0 AND completion_rate <= 100" json:"completion_rate"`
	Summary        string    `gorm:"type:text" json:"summary"`
	CreatedAt      time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

// DailyReport 日报
type DailyReport struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	ReportDate       time.Time `gorm:"type:date;not null;uniqueIndex" json:"report_date"`
	ContentRaw       string    `gorm:"type:text" json:"content_raw"`
	ContentStructured string   `gorm:"type:json" json:"content_structured"`
	CreatedAt        time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt        time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
}

// WeeklyReport 周报
type WeeklyReport struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	WeekStart       time.Time  `gorm:"type:date;not null;uniqueIndex:uk_weekly_report_range" json:"week_start"`
	WeekEnd         time.Time  `gorm:"type:date;not null;uniqueIndex:uk_weekly_report_range" json:"week_end"`
	SourceDailyIDs  string     `gorm:"type:json" json:"source_daily_ids"`
	SummaryRaw      string     `gorm:"type:text" json:"summary_raw"`
	SummaryAI       string     `gorm:"type:text" json:"summary_ai"`
	CreatedAt       time.Time  `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

// ChatCapture 聊天提炼记录
type ChatCapture struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	InputText      string    `gorm:"type:text;not null" json:"input_text"`
	ExtractedTasks string    `gorm:"type:json" json:"extracted_tasks"`
	CaptureDate    time.Time `gorm:"type:date;not null;index" json:"capture_date"`
	SavedLocal     bool      `gorm:"type:tinyint(1);default:1" json:"saved_local"`
	CreatedAt      time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}
