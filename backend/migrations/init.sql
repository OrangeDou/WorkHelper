-- 建议在 MySQL 8.x 执行
SET NAMES utf8mb4;
SET time_zone = '+08:00';

CREATE DATABASE IF NOT EXISTS workhelper
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_0900_ai_ci;

USE workhelper;

-- 1) TODO 主表（日计划/周计划）
CREATE TABLE IF NOT EXISTS todo_plan (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '���键',
  plan_type ENUM('daily','weekly') NOT NULL COMMENT '计划类型',
  title VARCHAR(255) NOT NULL COMMENT '标题',
  description TEXT NULL COMMENT '描述',
  status ENUM('todo','doing','done','archived') NOT NULL DEFAULT 'todo' COMMENT '状态',
  priority TINYINT UNSIGNED NOT NULL DEFAULT 3 COMMENT '优先级 1-5',
  due_at DATETIME NULL COMMENT '截止时间',
  tags JSON NULL COMMENT '标签 JSON 数组',
  start_date DATE NOT NULL COMMENT '计划开始日期',
  end_date DATE NULL COMMENT '计划结束日期',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  CHECK (priority BETWEEN 1 AND 5),
  CHECK (end_date IS NULL OR end_date >= start_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='TODO 计划表';

CREATE INDEX idx_todo_plan_query
  ON todo_plan(plan_type, start_date, end_date, status);
CREATE INDEX idx_todo_plan_due_at
  ON todo_plan(due_at);

-- 2) TODO 扩展属性（自定义字段）
CREATE TABLE IF NOT EXISTS todo_plan_meta (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  plan_id BIGINT UNSIGNED NOT NULL,
  meta_key VARCHAR(100) NOT NULL,
  meta_type ENUM('text','number','date','select','multi_select','bool') NOT NULL,
  meta_value TEXT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_todo_plan_meta (plan_id, meta_key),
  CONSTRAINT fk_todo_plan_meta_plan
    FOREIGN KEY (plan_id) REFERENCES todo_plan(id)
    ON DELETE CASCADE ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='TODO 扩展属性';

CREATE INDEX idx_todo_plan_meta_key
  ON todo_plan_meta(meta_key);

-- 3) TODO 完成度打卡/复盘
CREATE TABLE IF NOT EXISTS todo_checkin (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  plan_id BIGINT UNSIGNED NOT NULL,
  checkin_date DATE NOT NULL,
  completion_rate DECIMAL(5,2) NOT NULL DEFAULT 0.00 COMMENT '0-100',
  summary TEXT NULL COMMENT '复盘内容',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_todo_checkin (plan_id, checkin_date),
  CONSTRAINT fk_todo_checkin_plan
    FOREIGN KEY (plan_id) REFERENCES todo_plan(id)
    ON DELETE CASCADE ON UPDATE RESTRICT,
  CHECK (completion_rate >= 0 AND completion_rate <= 100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='TODO 完成度记录';

CREATE INDEX idx_todo_checkin_date
  ON todo_checkin(checkin_date);

-- 4) 日报
CREATE TABLE IF NOT EXISTS daily_report (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  report_date DATE NOT NULL,
  content_raw TEXT NULL COMMENT '原始内容',
  content_structured JSON NULL COMMENT '结构化内容',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_daily_report_date (report_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='日报';

CREATE INDEX idx_daily_report_date
  ON daily_report(report_date);

-- 5) 周报（包含 AI 润色）
CREATE TABLE IF NOT EXISTS weekly_report (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  week_start DATE NOT NULL,
  week_end DATE NOT NULL,
  source_daily_ids JSON NULL COMMENT '来源日报 ID 列表',
  summary_raw TEXT NULL COMMENT '原始汇总',
  summary_ai TEXT NULL COMMENT 'AI 润色',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_weekly_report_range (week_start, week_end),
  CHECK (week_end >= week_start)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='周报';

CREATE INDEX idx_weekly_report_start
  ON weekly_report(week_start);

-- 6) 会议纪要
CREATE TABLE IF NOT EXISTS meeting_note (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  title VARCHAR(255) NOT NULL,
  meeting_type VARCHAR(50) NOT NULL DEFAULT 'general',
  meeting_time DATETIME NOT NULL,
  duration_min INT UNSIGNED NULL,
  content LONGTEXT NULL,
  decision_items JSON NULL,
  action_items JSON NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会议纪要';

CREATE INDEX idx_meeting_time
  ON meeting_note(meeting_time);
CREATE INDEX idx_meeting_type_time
  ON meeting_note(meeting_type, meeting_time);

-- 7) 会议参会者
CREATE TABLE IF NOT EXISTS meeting_attendee (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  meeting_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(100) NOT NULL,
  role VARCHAR(100) NULL,
  attended TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_meeting_attendee_meeting (meeting_id),
  CONSTRAINT fk_meeting_attendee_meeting
    FOREIGN KEY (meeting_id) REFERENCES meeting_note(id)
    ON DELETE CASCADE ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会议参会者';

-- 8) 书签分类
CREATE TABLE IF NOT EXISTS bookmark_category (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name VARCHAR(100) NOT NULL,
  color VARCHAR(20) NULL,
  icon VARCHAR(100) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_bookmark_category_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='书签分类';

CREATE INDEX idx_bookmark_category_sort
  ON bookmark_category(sort_order);

-- 9) 书签条目
CREATE TABLE IF NOT EXISTS bookmark_item (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  category_id BIGINT UNSIGNED NOT NULL,
  title VARCHAR(255) NOT NULL,
  url VARCHAR(1024) NOT NULL,
  color VARCHAR(20) NULL,
  icon VARCHAR(100) NULL,
  description VARCHAR(500) NULL,
  sort_order INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_bookmark_item_category_sort (category_id, sort_order),
  CONSTRAINT fk_bookmark_item_category
    FOREIGN KEY (category_id) REFERENCES bookmark_category(id)
    ON DELETE CASCADE ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='书签条目';

-- 10) 自定义偏好配置
CREATE TABLE IF NOT EXISTS custom_preference (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  module VARCHAR(50) NOT NULL COMMENT 'todo/meeting/bookmark/ui',
  pref_key VARCHAR(100) NOT NULL,
  pref_value JSON NOT NULL,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_custom_preference (module, pref_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='自定义偏好';

-- 11) 聊天提炼记录
CREATE TABLE IF NOT EXISTS chat_capture (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  input_text TEXT NOT NULL,
  extracted_tasks JSON NULL COMMENT '提炼后的任务列表',
  capture_date DATE NOT NULL,
  saved_local TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='聊天提炼记录';

CREATE INDEX idx_chat_capture_date
  ON chat_capture(capture_date);

-- 12) 提醒事件（用于每日/每周提醒）
CREATE TABLE IF NOT EXISTS reminder_event (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  reminder_type ENUM('daily_plan','daily_checkin','weekly_plan','weekly_report') NOT NULL,
  scheduled_at DATETIME NOT NULL,
  status ENUM('pending','sent','failed') NOT NULL DEFAULT 'pending',
  payload JSON NULL,
  sent_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='提醒事件';

CREATE INDEX idx_reminder_event_schedule
  ON reminder_event(status, scheduled_at);

-- 初始化数据
INSERT INTO bookmark_category (name, color, icon, sort_order)
VALUES
  ('常用工具', '#4F46E5', 'tool', 1),
  ('开发文档', '#10B981', 'book', 2),
  ('团队协作', '#F59E0B', 'users', 3)
ON DUPLICATE KEY UPDATE
  color = VALUES(color),
  icon = VALUES(icon),
  sort_order = VALUES(sort_order);
