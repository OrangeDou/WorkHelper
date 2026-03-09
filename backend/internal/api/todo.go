package api

import (
	"strconv"
	"time"
	"workhelper/internal/model"
	"workhelper/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetTodos 获取 TODO 列表
func GetTodos(c *gin.Context) {
	planType := c.Query("plan_type")
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	query := repository.DB.Model(&model.TodoPlan{})

	if planType != "" {
		query = query.Where("plan_type = ?", planType)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if startDate != "" {
		query = query.Where("start_date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("end_date <= ?", endDate)
	}

	var todos []model.TodoPlan
	if err := query.Order("created_at DESC").Find(&todos).Error; err != nil {
		InternalError(c, "Failed to fetch todos")
		return
	}

	SuccessResponse(c, todos)
}

// CreateTodo 创建 TODO
func CreateTodo(c *gin.Context) {
	var todo model.TodoPlan
	if err := c.ShouldBindJSON(&todo); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	if err := repository.DB.Create(&todo).Error; err != nil {
		InternalError(c, "Failed to create todo")
		return
	}

	SuccessResponse(c, todo)
}

// GetTodoByID 获取单个 TODO
func GetTodoByID(c *gin.Context) {
	id := c.Param("id")

	var todo model.TodoPlan
	if err := repository.DB.First(&todo, id).Error; err != nil {
		NotFound(c, "Todo not found")
		return
	}

	SuccessResponse(c, todo)
}

// UpdateTodo 更新 TODO
func UpdateTodo(c *gin.Context) {
	id := c.Param("id")

	var todo model.TodoPlan
	if err := repository.DB.First(&todo, id).Error; err != nil {
		NotFound(c, "Todo not found")
		return
	}

	if err := c.ShouldBindJSON(&todo); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	if err := repository.DB.Save(&todo).Error; err != nil {
		InternalError(c, "Failed to update todo")
		return
	}

	SuccessResponse(c, todo)
}

// DeleteTodo 删除 TODO
func DeleteTodo(c *gin.Context) {
	id := c.Param("id")

	if err := repository.DB.Delete(&model.TodoPlan{}, id).Error; err != nil {
		InternalError(c, "Failed to delete todo")
		return
	}

	SuccessResponse(c, gin.H{"message": "Todo deleted successfully"})
}

// TodoCheckin TODO 打卡
func TodoCheckin(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		CheckinDate    string  `json:"checkin_date"`
		CompletionRate float64 `json:"completion_rate"`
		Summary        string  `json:"summary"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	checkinDate, err := time.Parse("2006-01-02", req.CheckinDate)
	if err != nil {
		BadRequest(c, "Invalid date format")
		return
	}

	checkin := model.TodoCheckin{
		PlanID:         parseUint(id),
		CheckinDate:    checkinDate,
		CompletionRate: req.CompletionRate,
		Summary:        req.Summary,
	}

	if err := repository.DB.Create(&checkin).Error; err != nil {
		InternalError(c, "Failed to create checkin")
		return
	}

	SuccessResponse(c, checkin)
}

// GetTodoSummary 获取 TODO 统计
func GetTodoSummary(c *gin.Context) {
	period := c.DefaultQuery("period", "day")

	now := time.Now()
	var startDate time.Time

	switch period {
	case "day":
		startDate = now.Truncate(24 * time.Hour)
	case "week":
		startDate = now.AddDate(0, 0, -int(now.Weekday()))
	case "month":
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	default:
		BadRequest(c, "Invalid period")
		return
	}

	var stats struct {
		Total       int64   `json:"total"`
		Done        int64   `json:"done"`
		InProgress  int64   `json:"in_progress"`
		Todo        int64   `json:"todo"`
		DoneRate    float64 `json:"done_rate"`
	}

	repository.DB.Model(&model.TodoPlan{}).
		Where("start_date >= ?", startDate.Format("2006-01-02")).
		Count(&stats.Total)

	repository.DB.Model(&model.TodoPlan{}).
		Where("start_date >= ? AND status = ?", startDate.Format("2006-01-02"), "done").
		Count(&stats.Done)

	repository.DB.Model(&model.TodoPlan{}).
		Where("start_date >= ? AND status = ?", startDate.Format("2006-01-02"), "doing").
		Count(&stats.InProgress)

	repository.DB.Model(&model.TodoPlan{}).
		Where("start_date >= ? AND status = ?", startDate.Format("2006-01-02"), "todo").
		Count(&stats.Todo)

	if stats.Total > 0 {
		stats.DoneRate = float64(stats.Done) / float64(stats.Total) * 100
	}

	SuccessResponse(c, stats)
}

func parseUint(s string) uint {
	val, _ := strconv.ParseUint(s, 10, 32)
	return uint(val)
}
