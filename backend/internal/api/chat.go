package api

import (
	"time"
	"workhelper/internal/model"
	"workhelper/internal/repository"

	"github.com/gin-gonic/gin"
)

// ExtractChat 提炼聊天内容
func ExtractChat(c *gin.Context) {
	var req struct {
		InputText string `json:"input_text"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	// AI 提炼功能占位
	extractedTasks := []map[string]interface{}{
		{
			"title":       "示例任务：完成项目文档",
			"description": "根据聊天内容提炼的任务",
			"priority":    3,
			"tags":        []string{"文档", "项目"},
		},
	}

	SuccessResponse(c, gin.H{
		"input_text":      req.InputText,
		"extracted_tasks": extractedTasks,
		"message":         "AI 提炼功能暂未启用，此处返回示例数据",
	})
}

// CaptureChat 保存聊天提炼结果
func CaptureChat(c *gin.Context) {
	var req struct {
		InputText      string                 `json:"input_text"`
		ExtractedTasks []map[string]interface{} `json:"extracted_tasks"`
		CaptureDate    string                 `json:"capture_date"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	captureDate, err := time.Parse("2006-01-02", req.CaptureDate)
	if err != nil {
		BadRequest(c, "Invalid date format")
		return
	}

	capture := model.ChatCapture{
		InputText:      req.InputText,
		ExtractedTasks: req.ExtractedTasks,
		CaptureDate:    captureDate,
		SavedLocal:     true,
	}

	if err := repository.DB.Create(&capture).Error; err != nil {
		InternalError(c, "Failed to save chat capture")
		return
	}

	SuccessResponse(c, capture)
}
