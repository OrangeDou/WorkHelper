package model

import "time"

// MeetingNote 会议纪要
type MeetingNote struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Title        string     `gorm:"type:varchar(255);not null" json:"title"`
	MeetingType  string     `gorm:"type:varchar(50);default:'general'" json:"meeting_type"`
	MeetingTime  time.Time  `gorm:"type:datetime;not null;index" json:"meeting_time"`
	DurationMin  *uint      `gorm:"type:int unsigned" json:"duration_min"`
	Content      string     `gorm:"type:longtext" json:"content"`
	DecisionItems string    `gorm:"type:json" json:"decision_items"`
	ActionItems   string    `gorm:"type:json" json:"action_items"`
	CreatedAt    time.Time  `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`
}

// MeetingAttendee 会议参会者
type MeetingAttendee struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MeetingID uint      `gorm:"not null;index:idx_meeting_attendee_meeting" json:"meeting_id"`
	Name      string    `gorm:"type:varchar(100);not null" json:"name"`
	Role      string    `gorm:"type:varchar(100)" json:"role"`
	Attended  bool      `gorm:"type:tinyint(1);default:1" json:"attended"`
	CreatedAt time.Time `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}
