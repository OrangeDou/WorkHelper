package api

import (
	"time"
	"workhelper/internal/model"
	"workhelper/internal/repository"

	"github.com/gin-gonic/gin"
)

// CreateDailyReport 创建日报
func CreateDailyReport(c *gin.Context) {
	var req struct {
		ReportDate       string                 `json:"report_date"`
		ContentRaw       string                 `json:"content_raw"`
		ContentStructured map[string]interface{} `json:"content_structured"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	reportDate, err := time.Parse("2006-01-02", req.ReportDate)
	if err != nil {
		BadRequest(c, "Invalid date format")
		return
	}

	report := model.DailyReport{
		ReportDate:       reportDate,
		ContentRaw:       req.ContentRaw,
		ContentStructured: req.ContentStructured,
	}

	if err := repository.DB.Where("report_date = ?", reportDate).FirstOrCreate(&report).Error; err != nil {
		InternalError(c, "Failed to create daily report")
		return
	}

	SuccessResponse(c, report)
}

// GetDailyReport 获取日报
func GetDailyReport(c *gin.Context) {
	dateStr := c.Query("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	reportDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		BadRequest(c, "Invalid date format")
		return
	}

	var report model.DailyReport
	if err := repository.DB.Where("report_date = ?", reportDate).First(&report).Error; err != nil {
		NotFound(c, "Daily report not found")
		return
	}

	SuccessResponse(c, report)
}

// GenerateWeeklyReport 生成周报
func GenerateWeeklyReport(c *gin.Context) {
	var req struct {
		WeekStart string `json:"week_start"`
		WeekEnd   string `json:"week_end"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	weekStart, err := time.Parse("2006-01-02", req.WeekStart)
	if err != nil {
		BadRequest(c, "Invalid start date format")
		return
	}

	weekEnd, err := time.Parse("2006-01-02", req.WeekEnd)
	if err != nil {
		BadRequest(c, "Invalid end date format")
		return
	}

	// 查找本周的日报
	var dailyReports []model.DailyReport
	if err := repository.DB.Where("report_date >= ? AND report_date <= ?", weekStart, weekEnd).
		Find(&dailyReports).Error; err != nil {
		InternalError(c, "Failed to fetch daily reports")
		return
	}

	// 汇总内容
	var summaryRaw string
	for _, dr := range dailyReports {
		summaryRaw += dr.ContentRaw + "\n"
	}

	// AI 润色功能占位
	summaryAI := "[AI 润色功能暂未启用，此处将显示 AI 生成的周报]"

	report := model.WeeklyReport{
		WeekStart:  weekStart,
		WeekEnd:    weekEnd,
		SummaryRaw: summaryRaw,
		SummaryAI:  summaryAI,
	}

	if err := repository.DB.Where("week_start = ? AND week_end = ?", weekStart, weekEnd).
		FirstOrCreate(&report).Error; err != nil {
		InternalError(c, "Failed to create weekly report")
		return
	}

	SuccessResponse(c, report)
}

// GetWeeklyReport 获取周报
func GetWeeklyReport(c *gin.Context) {
	weekStart := c.Query("week_start")
	if weekStart == "" {
		// 默认本周一
		now := time.Now()
		weekStart = now.AddDate(0, 0, -int(now.Weekday())).Format("2006-01-02")
	}

	var report model.WeeklyReport
	if err := repository.DB.Where("week_start = ?", weekStart).First(&report).Error; err != nil {
		NotFound(c, "Weekly report not found")
		return
	}

	SuccessResponse(c, report)
}
