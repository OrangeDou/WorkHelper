package model

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	CORS     CORSConfig     `yaml:"cors"`
	AI       AIConfig       `yaml:"ai"`
	Reminder ReminderConfig `yaml:"reminder"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	Charset  string `yaml:"charset"`
	Loc      string `yaml:"loc"`
}

// DSN 返回数据库连接字符串
func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=%s",
		d.User, d.Password, d.Host, d.Port, d.DBName, d.Charset, d.Loc)
}

// CORSConfig 跨域配置
type CORSConfig struct {
	Enabled bool     `yaml:"enabled"`
	Origins []string `yaml:"origins"`
}

// AIConfig AI配置
type AIConfig struct {
	Enabled bool   `yaml:"enabled"`
	Provider string `yaml:"provider"`
	APIKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
}

// ReminderConfig 提醒配置
type ReminderConfig struct {
	DailyPlanTime    string `yaml:"daily_plan_time"`
	DailyCheckinTime string `yaml:"daily_checkin_time"`
	WeeklyPlanTime   string `yaml:"weekly_plan_time"`
	WeeklyReportDay  int    `yaml:"weekly_report_day"`
	WeeklyReportTime string `yaml:"weekly_report_time"`
}

// LoadConfig 从文件加载配置
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}
