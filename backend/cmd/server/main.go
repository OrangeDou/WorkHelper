package main

import (
	"fmt"
	"log"
	"workhelper/internal/api"
	"workhelper/internal/model"
	"workhelper/internal/repository"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := model.LoadConfig("../../configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	if err := repository.InitDatabase(&cfg.Database); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}

	// 自动迁移
	if err := repository.AutoMigrate(); err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 创建路由
	r := gin.Default()

	// 配置 CORS
	if cfg.CORS.Enabled {
		r.Use(cors.New(cors.Config{
			AllowOrigins:     cfg.CORS.Origins,
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
			ExposeHeaders:    []string{"Content-Length"},
			AllowCredentials: true,
		}))
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		api.SuccessResponse(c, gin.H{
			"status": "ok",
			"message": "Workhelper API is running",
		})
	})

	// API 路由组
	apiGroup := r.Group("/api")
	{
		// TODO 路由
		todoGroup := apiGroup.Group("/todos")
		{
			todoGroup.GET("", api.GetTodos)
			todoGroup.POST("", api.CreateTodo)
			todoGroup.GET("/:id", api.GetTodoByID)
			todoGroup.PUT("/:id", api.UpdateTodo)
			todoGroup.DELETE("/:id", api.DeleteTodo)
			todoGroup.POST("/:id/checkin", api.TodoCheckin)
			todoGroup.GET("/summary", api.GetTodoSummary)
		}

		// 日报/周报路由
		reportGroup := apiGroup.Group("/reports")
		{
			reportGroup.POST("/daily", api.CreateDailyReport)
			reportGroup.GET("/daily", api.GetDailyReport)
			reportGroup.POST("/weekly/generate", api.GenerateWeeklyReport)
			reportGroup.GET("/weekly", api.GetWeeklyReport)
		}

		// 会议路由
		meetingGroup := apiGroup.Group("/meetings")
		{
			meetingGroup.GET("", api.GetMeetings)
			meetingGroup.POST("", api.CreateMeeting)
			meetingGroup.GET("/:id", api.GetMeetingByID)
			meetingGroup.PUT("/:id", api.UpdateMeeting)
			meetingGroup.DELETE("/:id", api.DeleteMeeting)
			meetingGroup.GET("/stats", api.GetMeetingStats)
		}

		// 书签路由
		bookmarkGroup := apiGroup.Group("/bookmarks")
		{
			bookmarkGroup.GET("/categories", api.GetBookmarkCategories)
			bookmarkGroup.POST("/categories", api.CreateBookmarkCategory)
			bookmarkGroup.GET("", api.GetBookmarks)
			bookmarkGroup.POST("", api.CreateBookmark)
			bookmarkGroup.PUT("/:id", api.UpdateBookmark)
			bookmarkGroup.DELETE("/:id", api.DeleteBookmark)
		}

		// 聊天提炼路由
		chatGroup := apiGroup.Group("/chat")
		{
			chatGroup.POST("/extract", api.ExtractChat)
			chatGroup.POST("/capture", api.CaptureChat)
		}

		// 设置路由
		prefGroup := apiGroup.Group("/preferences")
		{
			prefGroup.GET("", api.GetPreferences)
			prefGroup.PUT("", api.UpdatePreferences)
		}
	}

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
