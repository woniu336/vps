package service

import (
	"fmt"
	"time"
	"vps-manager/models"
	"vps-manager/storage"
)

// VPSService 虚拟主机服务
type VPSService struct {
	store storage.Store
}

// NewVPSService 创建新的VPS服务
func NewVPSService(store storage.Store) *VPSService {
	return &VPSService{store: store}
}

// CreateVPS 创建VPS
func (s *VPSService) CreateVPS(name string, cost float64, currency, url, description string, expireDate *string, monthlyExpireDay *int) (*models.VPS, error) {
	if name == "" {
		return nil, fmt.Errorf("VPS名称不能为空")
	}

	if cost <= 0 {
		return nil, fmt.Errorf("成本必须大于0")
	}

	if currency == "" {
		currency = "USD"
	}

	// 验证到期日期
	if expireDate != nil && monthlyExpireDay != nil {
		return nil, fmt.Errorf("不能同时设置固定到期日期和月度到期日")
	}

	if expireDate == nil && monthlyExpireDay == nil {
		return nil, fmt.Errorf("必须设置固定到期日期或月度到期日之一")
	}

	vps := &models.VPS{
		ID:               generateID(),
		Name:             name,
		Cost:             cost,
		Currency:         currency,
		ExpireDate:       expireDate,
		MonthlyExpireDay: monthlyExpireDay,
		URL:              url,
		Description:      description,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.store.CreateVPS(vps); err != nil {
		return nil, err
	}

	return vps, nil
}

// GetVPS 获取单个VPS
func (s *VPSService) GetVPS(id string) (*models.VPS, error) {
	return s.store.GetVPS(id)
}

// ListVPS 列出所有VPS
func (s *VPSService) ListVPS() ([]*models.VPS, error) {
	return s.store.ListVPS()
}

// UpdateVPS 更新VPS信息
func (s *VPSService) UpdateVPS(id, name string, cost float64, currency, url, description string, expireDate *string, monthlyExpireDay *int) (*models.VPS, error) {
	vps, err := s.store.GetVPS(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		vps.Name = name
	}

	if cost > 0 {
		vps.Cost = cost
	}

	if currency != "" {
		vps.Currency = currency
	}

	if url != "" {
		vps.URL = url
	}

	if description != "" {
		vps.Description = description
	}

	// 处理到期日期更新
	if expireDate != nil && monthlyExpireDay != nil {
		return nil, fmt.Errorf("不能同时设置固定到期日期和月度到期日")
	}

	if expireDate != nil {
		vps.ExpireDate = expireDate
		vps.MonthlyExpireDay = nil
	} else if monthlyExpireDay != nil {
		vps.MonthlyExpireDay = monthlyExpireDay
		vps.ExpireDate = nil
	}

	vps.UpdatedAt = time.Now()

	if err := s.store.UpdateVPS(vps); err != nil {
		return nil, err
	}

	return vps, nil
}

// DeleteVPS 删除VPS
func (s *VPSService) DeleteVPS(id string) error {
	return s.store.DeleteVPS(id)
}

// CheckReminders 检查需要提醒的VPS
func (s *VPSService) CheckReminders(reminderDays int) ([]*models.ReminderInfo, error) {
	if reminderDays <= 0 {
		reminderDays = 3
	}

	vpsList, err := s.store.ListVPS()
	if err != nil {
		return nil, err
	}

	var reminders []*models.ReminderInfo
	now := time.Now()

	for _, vps := range vpsList {
		expireDate := s.getNextExpireDate(vps)
		if expireDate == nil {
			continue
		}

		daysLeft := int(expireDate.Sub(now).Hours() / 24)

		// 检查是否在提醒期内
		if daysLeft >= 0 && daysLeft <= reminderDays {
			reminder := &models.ReminderInfo{
				VPSID:      vps.ID,
				Name:       vps.Name,
				DaysLeft:   daysLeft,
				ExpireDate: expireDate.Format("2006-01-02"),
				Cost:       vps.Cost,
				Currency:   vps.Currency,
				URL:        vps.URL,
				CheckTime:  now,
			}
			reminders = append(reminders, reminder)
		}
	}

	return reminders, nil
}

// GetNextExpireDate 获取下次到期日期
func (s *VPSService) GetNextExpireDate(vpsID string) (*time.Time, error) {
	vps, err := s.store.GetVPS(vpsID)
	if err != nil {
		return nil, err
	}

	return s.getNextExpireDate(vps), nil
}

// 内部方法

func (s *VPSService) getNextExpireDate(vps *models.VPS) *time.Time {
	now := time.Now()

	// 固定到期日期
	if vps.ExpireDate != nil {
		expireDate, err := time.Parse("2006-01-02", *vps.ExpireDate)
		if err == nil {
			return &expireDate
		}
	}

	// 月度到期日
	if vps.MonthlyExpireDay != nil {
		day := *vps.MonthlyExpireDay
		currentYear := now.Year()
		currentMonth := now.Month()

		// 尝试本月
		nextExpire := time.Date(currentYear, currentMonth, day, 0, 0, 0, 0, now.Location())
		if nextExpire.After(now) {
			return &nextExpire
		}

		// 尝试下月
		nextMonth := currentMonth + 1
		nextYear := currentYear
		if nextMonth > 12 {
			nextMonth = 1
			nextYear++
		}

		nextExpire = time.Date(nextYear, nextMonth, day, 0, 0, 0, 0, now.Location())
		return &nextExpire
	}

	return nil
}

// 生成唯一ID
func generateID() string {
	return fmt.Sprintf("vps_%d", time.Now().UnixNano())
}
