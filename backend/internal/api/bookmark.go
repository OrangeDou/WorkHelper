package api

import (
	"workhelper/internal/model"
	"workhelper/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetBookmarkCategories 获取书签分类
func GetBookmarkCategories(c *gin.Context) {
	var categories []model.BookmarkCategory
	if err := repository.DB.Order("sort_order ASC").Find(&categories).Error; err != nil {
		InternalError(c, "Failed to fetch bookmark categories")
		return
	}

	SuccessResponse(c, categories)
}

// CreateBookmarkCategory 创建书签分类
func CreateBookmarkCategory(c *gin.Context) {
	var category model.BookmarkCategory
	if err := c.ShouldBindJSON(&category); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	if err := repository.DB.Create(&category).Error; err != nil {
		InternalError(c, "Failed to create bookmark category")
		return
	}

	SuccessResponse(c, category)
}

// GetBookmarks 获取书签列表
func GetBookmarks(c *gin.Context) {
	categoryID := c.Query("category_id")

	query := repository.DB.Model(&model.BookmarkItem{})

	if categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	var bookmarks []model.BookmarkItem
	if err := query.Order("sort_order ASC").Find(&bookmarks).Error; err != nil {
		InternalError(c, "Failed to fetch bookmarks")
		return
	}

	SuccessResponse(c, bookmarks)
}

// CreateBookmark 创建书签
func CreateBookmark(c *gin.Context) {
	var bookmark model.BookmarkItem
	if err := c.ShouldBindJSON(&bookmark); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	if err := repository.DB.Create(&bookmark).Error; err != nil {
		InternalError(c, "Failed to create bookmark")
		return
	}

	SuccessResponse(c, bookmark)
}

// UpdateBookmark 更新书签
func UpdateBookmark(c *gin.Context) {
	id := c.Param("id")

	var bookmark model.BookmarkItem
	if err := repository.DB.First(&bookmark, id).Error; err != nil {
		NotFound(c, "Bookmark not found")
		return
	}

	if err := c.ShouldBindJSON(&bookmark); err != nil {
		BadRequest(c, "Invalid request body")
		return
	}

	if err := repository.DB.Save(&bookmark).Error; err != nil {
		InternalError(c, "Failed to update bookmark")
		return
	}

	SuccessResponse(c, bookmark)
}

// DeleteBookmark 删除书签
func DeleteBookmark(c *gin.Context) {
	id := c.Param("id")

	if err := repository.DB.Delete(&model.BookmarkItem{}, id).Error; err != nil {
		InternalError(c, "Failed to delete bookmark")
		return
	}

	SuccessResponse(c, gin.H{"message": "Bookmark deleted successfully"})
}
