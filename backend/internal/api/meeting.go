package api

import (
	"strconv"
	"time"
	"workhelper/internal/model"
	"workhelper/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetMeetings 获取会议列表
func GetMeetings(c *gin.Context) {
	start := c.Query("start")
	end := c.Query("end")
	meetingType := c.Query("meeting_type")

	query := repository.DB.Model(&model.MeetingNote{})

	if start != "" {
		query = query.Where("meeting_time >= ?", start)
	}
	if end != "" {
		query = query.Where("meeting_time <= ?", end)
	}
	if meetingType != "" {
		query = query.Where("meeting_type = ?", meetingType)
	}

	var meetings []model.MeetingNote
	if err := query.Order("meeting_time DESC").Find(&meetings).Error; err != nil {
		InternalError(c, "Failed to fetch meetings")
		return
	}

	SuccessResponse(c, meetings)
}

// CreateMeeting 创建会议
func CreateMeeting(c *gin.Context) {
	var meeting model.MeetingNote
	if err := c.ShouldBindJSON(&meeting); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	if err := repository.DB.Create(&meeting).Error; err != nil {
		InternalError(c, "Failed to create meeting")
		return
	}

	SuccessResponse(c, meeting)
}

// GetMeetingByID 获取单个会议
func GetMeetingByID(c *gin.Context) {
	id := c.Param("id")

	var meeting model.MeetingNote
	if err := repository.DB.Preload("Attendees").First(&meeting, id).Error; err != nil {
		NotFound(c, "Meeting not found")
		return
	}

	SuccessResponse(c, meeting)
}

// UpdateMeeting 更新会议
func UpdateMeeting(c *gin.Context) {
	id := c.Param("id")

	var meeting model.MeetingNote
	if err := repository.DB.First(&meeting, id).Error; err != nil {
		NotFound(c, "Meeting not found")
		return
	}

	if err := c.ShouldBindJSON(&meeting); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	if err := repository.DB.Save(&meeting).Error; err != nil {
		InternalError(c, "Failed to update meeting")
		return
	}

	SuccessResponse(c, meeting)
}

// DeleteMeeting 删除会议
func DeleteMeeting(c *gin.Context) {
	id := c.Param("id")

	if err := repository.DB.Delete(&model.MeetingNote{}, id).Error; err != nil {
		InternalError(c, "Failed to delete meeting")
		return
	}

	SuccessResponse(c, gin.H{"message": "Meeting deleted successfully"})
}

// GetMeetingStats 获取会议统计
func GetMeetingStats(c *gin.Context) {
	month := c.DefaultQuery("month", time.Now().Format("2006-01"))

	startDate := month + "-01"
	endDate := month + "-31"

	var stats struct {
		TotalMeetings int64            `json:"total_meetings"`
		ByType        map[string]int64 `json:"by_type"`
		TotalDuration int              `json:"total_duration_min"`
	}

	stats.ByType = make(map[string]int64)

	repository.DB.Model(&model.MeetingNote{}).
		Where("meeting_time >= ? AND meeting_time <= ?", startDate, endDate).
		Count(&stats.TotalMeetings)

	var meetings []model.MeetingNote
	repository.DB.Where("meeting_time >= ? AND meeting_time <= ?", startDate, endDate).
		Find(&meetings)

	for _, m := range meetings {
		stats.ByType[m.MeetingType]++
		if m.DurationMin != nil {
			stats.TotalDuration += int(*m.DurationMin)
		}
	}

	SuccessResponse(c, stats)
}
