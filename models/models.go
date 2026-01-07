package models

import "time"

// VPS 虚拟主机信息
type VPS struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Cost             float64    `json:"cost"`
	Currency         string     `json:"currency"` // "USD", "EUR", "CNY", "CAD"
	ExpireDate       *string    `json:"expireDate,omitempty"`       // 固定到期日期 (YYYY-MM-DD)
	MonthlyExpireDay *int       `json:"monthlyExpireDay,omitempty"` // 每月到期日（1-31）
	URL              string     `json:"url"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	Description      string     `json:"description"`
}

// NotificationConfig 通知配置
type NotificationConfig struct {
	Server struct {
		Port string `json:"port"` // 服务器端口，例如":8080"
	} `json:"server"`

	Telegram struct {
		Enabled   bool   `json:"enabled"`
		ChatID    string `json:"chatId"`
		BotToken  string `json:"botToken"`
		ReminderDay int   `json:"reminderDay"` // 到期前几天提醒，默认3天
	} `json:"telegram"`

	DingTalk struct {
		Enabled     bool   `json:"enabled"`
		WebhookURL  string `json:"webhookUrl"`
		Secret      string `json:"secret"`      // 签名密钥
		ReminderDay int    `json:"reminderDay"` // 到期前几天提醒，默认3天
	} `json:"dingtalk"`

	Exchange struct {
		APIKey     string `json:"apiKey"`
		BaseCurrency string `json:"baseCurrency"`
		CacheDurationHours int `json:"cacheDurationHours"`
	} `json:"exchange"`
}

// ReminderInfo 到期提醒信息
type ReminderInfo struct {
	VPSID      string    `json:"vpsId"`
	Name       string    `json:"name"`
	DaysLeft   int       `json:"daysLeft"`
	ExpireDate string    `json:"expireDate"`
	Cost       float64   `json:"cost"`
	Currency   string    `json:"currency"`
	URL        string    `json:"url"`
	CheckTime  time.Time `json:"checkTime"`
}

// User 用户信息
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"passwordHash"` // bcrypt哈希密码
	IsAdmin      bool      `json:"isAdmin"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// Session 用户会话
type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}
