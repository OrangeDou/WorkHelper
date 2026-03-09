package api

import (
	"workhelper/internal/model"
	"workhelper/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetPreferences 获取偏好设置
func GetPreferences(c *gin.Context) {
	module := c.Query("module")

	query := repository.DB.Model(&model.CustomPreference{})
	if module != "" {
		query = query.Where("module = ?", module)
	}

	var preferences []model.CustomPreference
	if err := query.Find(&preferences).Error; err != nil {
		InternalError(c, "Failed to fetch preferences")
		return
	}

	// 转换为 map 格式
	result := make(map[string]interface{})
	for _, pref := range preferences {
		key := pref.Module + "." + pref.PrefKey
		result[key] = pref.PrefValue
	}

	SuccessResponse(c, result)
}

// UpdatePreferences 更新偏好设置
func UpdatePreferences(c *gin.Context) {
	var req struct {
		Module   string                 `json:"module"`
		PrefKey  string                 `json:"pref_key"`
		PrefValue interface{}           `json:"pref_value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	pref := model.CustomPreference{
		Module:    req.Module,
		PrefKey:   req.PrefKey,
		PrefValue: req.PrefValue,
	}

	if err := repository.DB.Where("module = ? AND pref_key = ?", req.Module, req.PrefKey).
		Assign(pref).FirstOrCreate(&pref).Error; err != nil {
		InternalError(c, "Failed to update preference")
		return
	}

	SuccessResponse(c, pref)
}
