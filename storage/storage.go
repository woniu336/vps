package storage

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"time"
	"vps-manager/models"
	"golang.org/x/crypto/bcrypt"
)

// Store 数据存储接口
type Store interface {
	CreateVPS(vps *models.VPS) error
	GetVPS(id string) (*models.VPS, error)
	ListVPS() ([]*models.VPS, error)
	UpdateVPS(vps *models.VPS) error
	DeleteVPS(id string) error
	GetNotificationConfig() (*models.NotificationConfig, error)
	SaveNotificationConfig(config *models.NotificationConfig) error

	// 用户相关方法
	GetUser(username string) (*models.User, error)
	GetUserByID(id string) (*models.User, error)
	CreateUser(user *models.User) error
	UpdateUser(user *models.User) error
	ListUsers() ([]*models.User, error)

	// 会话相关方法
	CreateSession(session *models.Session) error
	GetSession(sessionID string) (*models.Session, error)
	DeleteSession(sessionID string) error
	CleanExpiredSessions() error
}

// JSONStore JSON文件存储实现
type JSONStore struct {
	vpsFile     string
	configFile  string
	usersFile   string
	sessionsFile string
	mu          sync.RWMutex
}

// NewJSONStore 创建新的JSON存储
func NewJSONStore(dataDir string) (*JSONStore, error) {
	// 创建数据目录
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	store := &JSONStore{
		vpsFile:     filepath.Join(dataDir, "vps.json"),
		configFile:  filepath.Join(dataDir, "config.json"),
		usersFile:   filepath.Join(dataDir, "users.json"),
		sessionsFile: filepath.Join(dataDir, "sessions.json"),
	}

	// 初始化默认用户（如果不存在）
	if err := store.initializeDefaultUser(); err != nil {
		return nil, fmt.Errorf("初始化默认用户失败: %w", err)
	}

	return store, nil
}

// CreateVPS 创建VPS
func (s *JSONStore) CreateVPS(vps *models.VPS) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	vpsList, err := s.readVPS()
	if err != nil {
		return err
	}

	// 检查ID是否存在
	for _, v := range vpsList {
		if v.ID == vps.ID {
			return fmt.Errorf("VPS ID %s 已存在", vps.ID)
		}
	}

	vpsList = append(vpsList, vps)
	return s.writeVPS(vpsList)
}

// GetVPS 获取单个VPS
func (s *JSONStore) GetVPS(id string) (*models.VPS, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	vpsList, err := s.readVPS()
	if err != nil {
		return nil, err
	}

	for _, vps := range vpsList {
		if vps.ID == id {
			return vps, nil
		}
	}

	return nil, fmt.Errorf("VPS %s 不存在", id)
}

// ListVPS 列出所有VPS
func (s *JSONStore) ListVPS() ([]*models.VPS, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.readVPS()
}

// UpdateVPS 更新VPS
func (s *JSONStore) UpdateVPS(vps *models.VPS) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	vpsList, err := s.readVPS()
	if err != nil {
		return err
	}

	for i, v := range vpsList {
		if v.ID == vps.ID {
			vpsList[i] = vps
			return s.writeVPS(vpsList)
		}
	}

	return fmt.Errorf("VPS %s 不存在", vps.ID)
}

// DeleteVPS 删除VPS
func (s *JSONStore) DeleteVPS(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	vpsList, err := s.readVPS()
	if err != nil {
		return err
	}

	for i, v := range vpsList {
		if v.ID == id {
			vpsList = append(vpsList[:i], vpsList[i+1:]...)
			return s.writeVPS(vpsList)
		}
	}

	return fmt.Errorf("VPS %s 不存在", id)
}

// GetNotificationConfig 获取通知配置
func (s *JSONStore) GetNotificationConfig() (*models.NotificationConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := ioutil.ReadFile(s.configFile)
	if err != nil {
		if os.IsNotExist(err) {
			// 返回默认配置
			config := &models.NotificationConfig{}
			config.Server.Port = ":8080"
			config.Telegram.ReminderDay = 3
			config.DingTalk.ReminderDay = 3
			config.Exchange.BaseCurrency = "USD"
			config.Exchange.CacheDurationHours = 24
			return config, nil
		}
		return nil, err
	}

	var config models.NotificationConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	if config.Server.Port == "" {
		config.Server.Port = ":8080"
	}
	if config.Telegram.ReminderDay == 0 {
		config.Telegram.ReminderDay = 3
	}
	if config.DingTalk.ReminderDay == 0 {
		config.DingTalk.ReminderDay = 3
	}
	// 只有BaseCurrency和CacheDurationHours设置默认值，APIKey为空时不设置默认值
	if config.Exchange.BaseCurrency == "" {
		config.Exchange.BaseCurrency = "USD"
	}
	if config.Exchange.CacheDurationHours == 0 {
		config.Exchange.CacheDurationHours = 24
	}

	return &config, nil
}

// SaveNotificationConfig 保存通知配置
func (s *JSONStore) SaveNotificationConfig(config *models.NotificationConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if config.Server.Port == "" {
		config.Server.Port = ":8080"
	}
	if config.Telegram.ReminderDay == 0 {
		config.Telegram.ReminderDay = 3
	}
	if config.DingTalk.ReminderDay == 0 {
		config.DingTalk.ReminderDay = 3
	}
	// 只有BaseCurrency和CacheDurationHours设置默认值，APIKey为空时不设置默认值
	if config.Exchange.BaseCurrency == "" {
		config.Exchange.BaseCurrency = "USD"
	}
	if config.Exchange.CacheDurationHours == 0 {
		config.Exchange.CacheDurationHours = 24
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	return ioutil.WriteFile(s.configFile, data, 0644)
}

// 内部方法

func (s *JSONStore) readVPS() ([]*models.VPS, error) {
	data, err := ioutil.ReadFile(s.vpsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.VPS{}, nil
		}
		return nil, fmt.Errorf("读取VPS文件失败: %w", err)
	}

	var vpsList []*models.VPS
	if err := json.Unmarshal(data, &vpsList); err != nil {
		return nil, fmt.Errorf("解析VPS文件失败: %w", err)
	}

	return vpsList, nil
}

func (s *JSONStore) writeVPS(vpsList []*models.VPS) error {
	data, err := json.MarshalIndent(vpsList, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化VPS失败: %w", err)
	}

	return ioutil.WriteFile(s.vpsFile, data, 0644)
}

// 初始化默认用户
func (s *JSONStore) initializeDefaultUser() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	users, err := s.readUsers()
	if err != nil {
		return err
	}

	// 如果还没有用户，创建默认管理员用户
	if len(users) == 0 {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("生成密码哈希失败: %w", err)
		}

		defaultUser := &models.User{
			ID:           fmt.Sprintf("user_%d", time.Now().UnixNano()),
			Username:     "admin",
			PasswordHash: string(hashedPassword),
			IsAdmin:      true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		users = append(users, defaultUser)
		return s.writeUsers(users)
	}

	return nil
}

// 用户相关方法
func (s *JSONStore) GetUser(username string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users, err := s.readUsers()
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if user.Username == username {
			return user, nil
		}
	}

	return nil, fmt.Errorf("用户 %s 不存在", username)
}

func (s *JSONStore) GetUserByID(id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users, err := s.readUsers()
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		if user.ID == id {
			return user, nil
		}
	}

	return nil, fmt.Errorf("用户ID %s 不存在", id)
}

func (s *JSONStore) CreateUser(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	users, err := s.readUsers()
	if err != nil {
		return err
	}

	// 检查用户名是否已存在
	for _, u := range users {
		if u.Username == user.Username {
			return fmt.Errorf("用户名 %s 已存在", user.Username)
		}
	}

	users = append(users, user)
	return s.writeUsers(users)
}

func (s *JSONStore) UpdateUser(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	users, err := s.readUsers()
	if err != nil {
		return err
	}

	for i, u := range users {
		if u.ID == user.ID {
			users[i] = user
			return s.writeUsers(users)
		}
	}

	return fmt.Errorf("用户 %s 不存在", user.ID)
}

func (s *JSONStore) ListUsers() ([]*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.readUsers()
}

// 会话相关方法
func (s *JSONStore) CreateSession(session *models.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessions, err := s.readSessions()
	if err != nil {
		return err
	}

	// 清理过期会话
	sessions = s.cleanExpiredSessions(sessions)

	// 添加新会话
	sessions = append(sessions, session)
	return s.writeSessions(sessions)
}

func (s *JSONStore) GetSession(sessionID string) (*models.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions, err := s.readSessions()
	if err != nil {
		return nil, err
	}

	for _, session := range sessions {
		if session.ID == sessionID && session.ExpiresAt.After(time.Now()) {
			return session, nil
		}
	}

	return nil, fmt.Errorf("会话不存在或已过期")
}

func (s *JSONStore) DeleteSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessions, err := s.readSessions()
	if err != nil {
		return err
	}

	for i, session := range sessions {
		if session.ID == sessionID {
			sessions = append(sessions[:i], sessions[i+1:]...)
			return s.writeSessions(sessions)
		}
	}

	return nil // 如果会话不存在，不返回错误
}

func (s *JSONStore) CleanExpiredSessions() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessions, err := s.readSessions()
	if err != nil {
		return err
	}

	sessions = s.cleanExpiredSessions(sessions)
	return s.writeSessions(sessions)
}

// 内部辅助方法
func (s *JSONStore) readUsers() ([]*models.User, error) {
	data, err := ioutil.ReadFile(s.usersFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.User{}, nil
		}
		return nil, fmt.Errorf("读取用户文件失败: %w", err)
	}

	var users []*models.User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, fmt.Errorf("解析用户文件失败: %w", err)
	}

	return users, nil
}

func (s *JSONStore) writeUsers(users []*models.User) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化用户失败: %w", err)
	}

	return ioutil.WriteFile(s.usersFile, data, 0644)
}

func (s *JSONStore) readSessions() ([]*models.Session, error) {
	data, err := ioutil.ReadFile(s.sessionsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.Session{}, nil
		}
		return nil, fmt.Errorf("读取会话文件失败: %w", err)
	}

	var sessions []*models.Session
	if err := json.Unmarshal(data, &sessions); err != nil {
		return nil, fmt.Errorf("解析会话文件失败: %w", err)
	}

	return sessions, nil
}

func (s *JSONStore) writeSessions(sessions []*models.Session) error {
	data, err := json.MarshalIndent(sessions, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化会话失败: %w", err)
	}

	return ioutil.WriteFile(s.sessionsFile, data, 0644)
}

func (s *JSONStore) cleanExpiredSessions(sessions []*models.Session) []*models.Session {
	now := time.Now()
	var validSessions []*models.Session
	for _, session := range sessions {
		if session.ExpiresAt.After(now) {
			validSessions = append(validSessions, session)
		}
	}
	return validSessions
}
