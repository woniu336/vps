package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
	"vps-manager/models"
	"vps-manager/service"
	"vps-manager/storage"
	"golang.org/x/crypto/bcrypt"
)

// Handler HTTP请求处理器
type Handler struct {
	store                 storage.Store
	vpsService            *service.VPSService
	notificationService   *service.NotificationService
}

// NewHandler 创建新的处理器
func NewHandler(store storage.Store, vpsService *service.VPSService, notificationService *service.NotificationService) *Handler {
	return &Handler{
		store:               store,
		vpsService:          vpsService,
		notificationService: notificationService,
	}
}

// Response 标准响应格式
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// CreateVPSRequest 创建VPS请求
type CreateVPSRequest struct {
	Name             string  `json:"name"`
	Cost             float64 `json:"cost"`
	Currency         string  `json:"currency"`
	URL              string  `json:"url"`
	Description      string  `json:"description"`
	ExpireDate       *string `json:"expireDate,omitempty"`
	MonthlyExpireDay *int    `json:"monthlyExpireDay,omitempty"`
}

// UpdateVPSRequest 更新VPS请求
type UpdateVPSRequest struct {
	Name             string  `json:"name,omitempty"`
	Cost             float64 `json:"cost,omitempty"`
	Currency         string  `json:"currency,omitempty"`
	URL              string  `json:"url,omitempty"`
	Description      string  `json:"description,omitempty"`
	ExpireDate       *string `json:"expireDate,omitempty"`
	MonthlyExpireDay *int    `json:"monthlyExpireDay,omitempty"`
}

// 响应助手函数
func writeJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, Response{Code: code, Message: message})
}

func writeSuccess(w http.ResponseWriter, code int, data interface{}) {
	writeJSON(w, code, Response{Code: code, Message: "success", Data: data})
}

// CreateVPS 创建VPS
func (h *Handler) CreateVPS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	var req CreateVPSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("请求格式错误: %v", err))
		return
	}

	vps, err := h.vpsService.CreateVPS(req.Name, req.Cost, req.Currency, req.URL, req.Description, req.ExpireDate, req.MonthlyExpireDay)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeSuccess(w, http.StatusCreated, vps)
}

// GetVPS 获取单个VPS
func (h *Handler) GetVPS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少id参数")
		return
	}

	vps, err := h.vpsService.GetVPS(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeSuccess(w, http.StatusOK, vps)
}

// ListVPS 列出所有VPS
func (h *Handler) ListVPS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	vpsList, err := h.vpsService.ListVPS()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if vpsList == nil {
		vpsList = []*models.VPS{}
	}

	writeSuccess(w, http.StatusOK, vpsList)
}

// UpdateVPS 更新VPS
func (h *Handler) UpdateVPS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少id参数")
		return
	}

	var req UpdateVPSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("请求格式错误: %v", err))
		return
	}

	vps, err := h.vpsService.UpdateVPS(id, req.Name, req.Cost, req.Currency, req.URL, req.Description, req.ExpireDate, req.MonthlyExpireDay)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeSuccess(w, http.StatusOK, vps)
}

// DeleteVPS 删除VPS
func (h *Handler) DeleteVPS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少id参数")
		return
	}

	if err := h.vpsService.DeleteVPS(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeSuccess(w, http.StatusOK, map[string]string{"id": id})
}

// CheckReminders 检查到期提醒
func (h *Handler) CheckReminders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	daysStr := r.URL.Query().Get("days")
	days := 3
	if daysStr != "" {
		if d, err := strconv.Atoi(daysStr); err == nil && d > 0 {
			days = d
		}
	}

	reminders, err := h.vpsService.CheckReminders(days)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if reminders == nil {
		reminders = []*models.ReminderInfo{}
	}

	// 如果有即将到期的VPS，发送通知
	if len(reminders) > 0 {
		go func() {
			if err := h.notificationService.SendReminderNotifications(reminders); err != nil {
				// 记录错误但不影响API响应
				fmt.Printf("发送通知失败: %v\n", err)
			}
		}()
	}

	writeSuccess(w, http.StatusOK, reminders)
}

// NotificationConfigRequest 通知配置请求
type NotificationConfigRequest struct {
	ServerPort string `json:"serverPort"`

	TelegramEnabled  bool   `json:"telegramEnabled"`
	TelegramChatID   string `json:"telegramChatId"`
	TelegramBotToken string `json:"telegramBotToken"`
	TelegramReminderDay int `json:"telegramReminderDay"`

	DingTalkEnabled  bool   `json:"dingtalkEnabled"`
	DingTalkWebhook  string `json:"dingtalkWebhook"`
	DingTalkSecret   string `json:"dingtalkSecret"`
	DingTalkReminderDay int `json:"dingtalkReminderDay"`

	ExchangeAPIKey     string `json:"exchangeApiKey"`
	ExchangeBaseCurrency string `json:"exchangeBaseCurrency"`
	ExchangeCacheDurationHours int `json:"exchangeCacheDurationHours"`
}

// GetNotificationConfig 获取通知配置
func (h *Handler) GetNotificationConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	config, err := h.notificationService.GetNotificationConfig()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, http.StatusOK, config)
}

// SaveNotificationConfig 保存通知配置
func (h *Handler) SaveNotificationConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	var req NotificationConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("请求格式错误: %v", err))
		return
	}

	config := &models.NotificationConfig{}

	// 服务器端口配置
	config.Server.Port = req.ServerPort
	if config.Server.Port == "" {
		config.Server.Port = ":8080"
	}

	// Telegram配置
	config.Telegram.Enabled = req.TelegramEnabled
	config.Telegram.ChatID = req.TelegramChatID
	config.Telegram.BotToken = req.TelegramBotToken
	if req.TelegramReminderDay > 0 {
		config.Telegram.ReminderDay = req.TelegramReminderDay
	} else {
		config.Telegram.ReminderDay = 3
	}

	// 钉钉配置
	config.DingTalk.Enabled = req.DingTalkEnabled
	config.DingTalk.WebhookURL = req.DingTalkWebhook
	config.DingTalk.Secret = req.DingTalkSecret
	if req.DingTalkReminderDay > 0 {
		config.DingTalk.ReminderDay = req.DingTalkReminderDay
	} else {
		config.DingTalk.ReminderDay = 3
	}

	// 汇率API配置
	config.Exchange.APIKey = req.ExchangeAPIKey
	config.Exchange.BaseCurrency = req.ExchangeBaseCurrency
	if req.ExchangeCacheDurationHours > 0 {
		config.Exchange.CacheDurationHours = req.ExchangeCacheDurationHours
	} else {
		config.Exchange.CacheDurationHours = 24
	}

	if err := h.notificationService.SaveNotificationConfig(config); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, http.StatusOK, config)
}

// TestTelegramNotification 测试Telegram通知
func (h *Handler) TestTelegramNotification(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	testMessage := "这是来自VPS管理系统的测试消息"
	if err := h.notificationService.SendTelegramMessage(testMessage); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("发送失败: %v", err))
		return
	}

	writeSuccess(w, http.StatusOK, map[string]string{"message": "测试消息已发送"})
}

// TestDingTalkNotification 测试钉钉通知
func (h *Handler) TestDingTalkNotification(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	testMessage := "这是来自VPS管理系统的测试消息"
	if err := h.notificationService.SendDingTalkMessage(testMessage); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("发送失败: %v", err))
		return
	}

	writeSuccess(w, http.StatusOK, map[string]string{"message": "测试消息已发送"})
}

// ===========================================
// 用户认证相关函数
// ===========================================

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

// 会话Cookie名称
const (
	sessionCookieName = "vps_session"
	sessionDuration   = 24 * time.Hour // 会话有效期24小时
)

// Login 用户登录
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("请求格式错误: %v", err))
		return
	}

	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "用户名和密码不能为空")
		return
	}

	// 获取用户
	user, err := h.store.GetUser(req.Username)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		writeError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	// 创建会话
	sessionID := fmt.Sprintf("session_%d", time.Now().UnixNano())
	session := &models.Session{
		ID:        sessionID,
		UserID:    user.ID,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(sessionDuration),
	}

	if err := h.store.CreateSession(session); err != nil {
		writeError(w, http.StatusInternalServerError, "创建会话失败")
		return
	}

	// 设置Cookie
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionID,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})

	userResponse := map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
		"isAdmin":  user.IsAdmin,
	}

	writeSuccess(w, http.StatusOK, userResponse)
}

// Logout 用户登出
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 获取会话Cookie
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil && cookie.Value != "" {
		// 删除会话
		h.store.DeleteSession(cookie.Value)
	}

	// 清除Cookie
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
	})

	writeSuccess(w, http.StatusOK, map[string]string{"message": "已退出登录"})
}

// GetCurrentUser 获取当前用户信息
func (h *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	user := h.getCurrentUser(r)
	if user == nil {
		writeError(w, http.StatusUnauthorized, "未登录")
		return
	}

	userResponse := map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
		"isAdmin":  user.IsAdmin,
	}

	writeSuccess(w, http.StatusOK, userResponse)
}

// ChangePassword 修改密码
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 验证用户登录
	currentUser := h.getCurrentUser(r)
	if currentUser == nil {
		writeError(w, http.StatusUnauthorized, "未登录")
		return
	}

	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("请求格式错误: %v", err))
		return
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		writeError(w, http.StatusBadRequest, "当前密码和新密码不能为空")
		return
	}

	if len(req.NewPassword) < 6 {
		writeError(w, http.StatusBadRequest, "新密码长度至少6位")
		return
	}

	// 验证当前密码
	user, err := h.store.GetUser(currentUser.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "获取用户信息失败")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		writeError(w, http.StatusBadRequest, "当前密码错误")
		return
	}

	// 生成新密码哈希
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "密码加密失败")
		return
	}

	// 更新用户密码
	user.PasswordHash = string(newHash)
	user.UpdatedAt = time.Now()
	if err := h.store.UpdateUser(user); err != nil {
		writeError(w, http.StatusInternalServerError, "更新密码失败")
		return
	}

	writeSuccess(w, http.StatusOK, map[string]string{"message": "密码修改成功"})
}

// 辅助函数

// getCurrentUser 获取当前登录用户
func (h *Handler) getCurrentUser(r *http.Request) *models.User {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil
	}

	session, err := h.store.GetSession(cookie.Value)
	if err != nil {
		return nil
	}

	// 检查会话是否过期
	if session.ExpiresAt.Before(time.Now()) {
		h.store.DeleteSession(cookie.Value)
		return nil
	}

	user, err := h.store.GetUserByID(session.UserID)
	if err != nil {
		return nil
	}

	return user
}

// RequireAuth 认证中间件
func (h *Handler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 登录和登出接口不需要认证
		if r.URL.Path == "/api/auth/login" || r.URL.Path == "/api/auth/logout" {
			next(w, r)
			return
		}

		// 检查用户是否已登录
		user := h.getCurrentUser(r)
		if user == nil {
			writeError(w, http.StatusUnauthorized, "请先登录")
			return
		}

		// 检查用户权限（如果需要管理员权限）
		if r.URL.Path == "/api/users" && !user.IsAdmin {
			writeError(w, http.StatusForbidden, "权限不足")
			return
		}

		// 用户已认证，继续处理请求
		next(w, r)
	}
}
