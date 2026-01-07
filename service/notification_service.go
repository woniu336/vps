package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"sync"
	"time"
	"vps-manager/models"
	"vps-manager/storage"
)

// NotificationService 通知服务
type NotificationService struct {
	store storage.Store
}

// NewNotificationService 创建新的通知服务
func NewNotificationService(store storage.Store) *NotificationService {
	return &NotificationService{store: store}
}

// SendTelegramMessage 发送Telegram消息
func (s *NotificationService) SendTelegramMessage(message string) error {
	config, err := s.store.GetNotificationConfig()
	if err != nil {
		return fmt.Errorf("获取配置失败: %w", err)
	}

	if !config.Telegram.Enabled || config.Telegram.BotToken == "" || config.Telegram.ChatID == "" {
		return fmt.Errorf("Telegram通知未配置")
	}

	return s.sendTelegramMessage(config.Telegram.BotToken, config.Telegram.ChatID, message)
}

// SendReminderNotifications 发送提醒通知
func (s *NotificationService) SendReminderNotifications(reminders []*models.ReminderInfo) error {
	if len(reminders) == 0 {
		return nil
	}

	config, err := s.store.GetNotificationConfig()
	if err != nil {
		return err
	}

	// 构建消息
	currentTime := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf("🚨 VPS 到期提醒（共 %d 个）\n\n🕒 通知时间：%s\n\n", len(reminders), currentTime)

	separator := "━━━━━━━━━━━━━━━━━━"

	for i, reminder := range reminders {
		// 添加分隔线（第一个VPS前不添加空行）
		if i > 0 {
			message += "\n"
		}
		message += separator + "\n\n"

		// 确定状态图标和剩余时间
		var statusIcon, timeLeft string
		if reminder.DaysLeft == 0 {
			statusIcon = "🔴"
			timeLeft = "今天到期"
		} else if reminder.DaysLeft <= 3 {
			statusIcon = "🟠"
			timeLeft = fmt.Sprintf("%d 天", reminder.DaysLeft)
		} else {
			statusIcon = "🟡"
			timeLeft = fmt.Sprintf("%d 天", reminder.DaysLeft)
		}

		// VPS名称和状态
		message += fmt.Sprintf("%s %s\n\n", statusIcon, reminder.Name)

		// 剩余时间
		message += fmt.Sprintf("⏳ 剩余时间：%s\n\n", timeLeft)

		// 到期日期
		message += fmt.Sprintf("📅 到期日期：%s\n\n", reminder.ExpireDate)

		// 费用
		message += fmt.Sprintf("💰 费用：%.2f %s\n\n", reminder.Cost, reminder.Currency)

		// 管理地址（如果有）
		if reminder.URL != "" {
			message += fmt.Sprintf("🔗 管理地址：%s\n", reminder.URL)
		}
	}

	// 添加最后的分隔线
	if len(reminders) > 0 {
		message += "\n" + separator
	}

	// 使用 sync.WaitGroup 并发发送通知
	var wg sync.WaitGroup

	// 发送Telegram通知
	if config.Telegram.Enabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.SendTelegramMessage(message); err != nil {
				// 记录错误但继续
				fmt.Printf("Telegram通知发送失败: %v\n", err)
			}
		}()
	}

	// 发送钉钉通知
	if config.DingTalk.Enabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.SendDingTalkMessage(message); err != nil {
				// 记录错误但继续
				fmt.Printf("钉钉通知发送失败: %v\n", err)
			}
		}()
	}

	// 等待所有通知发送完成
	wg.Wait()

	return nil
}

// GetNotificationConfig 获取通知配置
func (s *NotificationService) GetNotificationConfig() (*models.NotificationConfig, error) {
	return s.store.GetNotificationConfig()
}

// SaveNotificationConfig 保存通知配置
func (s *NotificationService) SaveNotificationConfig(config *models.NotificationConfig) error {
	return s.store.SaveNotificationConfig(config)
}

// 内部方法

func (s *NotificationService) sendTelegramMessage(botToken, chatID, message string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)

	payload := map[string]string{
		"chat_id": chatID,
		"text":    message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("Telegram API返回错误: %s", string(body))
	}

	return nil
}

// SendDingTalkMessage 发送钉钉消息
func (s *NotificationService) SendDingTalkMessage(message string) error {
	config, err := s.store.GetNotificationConfig()
	if err != nil {
		return fmt.Errorf("获取配置失败: %w", err)
	}

	if !config.DingTalk.Enabled || config.DingTalk.WebhookURL == "" {
		return fmt.Errorf("钉钉通知未配置")
	}

	return s.sendDingTalkMessage(config.DingTalk.WebhookURL, config.DingTalk.Secret, message)
}

// sendDingTalkMessage 发送钉钉消息（内部方法）
func (s *NotificationService) sendDingTalkMessage(webhookURL, secret, message string) error {
	timestamp := time.Now().UnixMilli()
	sign := ""

	// 如果配置了签名密钥，生成签名
	if secret != "" {
		sign = generateDingTalkSign(secret, timestamp)
	}

	// 构造完整URL
	finalURL := webhookURL
	if secret != "" {
		finalURL = fmt.Sprintf("%s&timestamp=%d&sign=%s", webhookURL, timestamp, url.QueryEscape(sign))
	}

	// 构造钉钉Markdown消息
	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": "VPS到期提醒",
			"text":  fmt.Sprintf("### VPS 到期提醒\n\n%s", message),
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := http.Post(finalURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	// 检查钉钉API响应
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if errcode, ok := result["errcode"].(float64); ok && errcode != 0 {
		errmsg := result["errmsg"]
		return fmt.Errorf("钉钉API返回错误 (errcode=%v): %v", errcode, errmsg)
	}

	return nil
}

// generateDingTalkSign 生成钉钉签名
func generateDingTalkSign(secret string, timestamp int64) string {
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}
