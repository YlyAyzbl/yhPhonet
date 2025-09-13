package sqlite

import (
	"fmt"
	"time"
)

// Logs 日志表结构体
type Logs struct {
	ID      uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	XLH     string `gorm:"type:text;not null" json:"xlh"`
	Status  string `gorm:"type:text;not null" json:"status"`
	ActTime string `gorm:"type:text;not null" json:"act_time"`
}

// CreateLog 创建日志记录
// 只需要传入xlh和status，act_time会自动生成
func CreateLog(xlh, status string) error {
	// 生成当前时间字符串
	actTime := time.Now().Format("2006-01-02 15:04:05")

	log := Logs{
		XLH:     xlh,
		Status:  status,
		ActTime: actTime,
	}

	result := DB.Create(&log)
	if result.Error != nil {
		return fmt.Errorf("创建日志记录失败: %w", result.Error)
	}

	return nil
}

// GetLogsByXLH 根据xlh获取日志记录
func GetLogsByXLH(xlh string) ([]Logs, error) {
	var logs []Logs
	result := DB.Where("xlh = ?", xlh).Order("id desc").Find(&logs)
	if result.Error != nil {
		return nil, fmt.Errorf("查询日志记录失败: %w", result.Error)
	}
	return logs, nil
}

// GetAllLogs 分页获取所有日志记录
func GetAllLogs(page, pageSize int) ([]Logs, int64, error) {
	var logs []Logs
	var total int64

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 查询总记录数
	if err := DB.Model(&Logs{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取总记录数失败: %w", err)
	}

	// 分页查询，按ID降序排列（最新的在前面）
	result := DB.Offset(offset).Limit(pageSize).Order("id desc").Find(&logs)
	if result.Error != nil {
		return nil, 0, fmt.Errorf("分页查询日志失败: %w", result.Error)
	}

	return logs, total, nil
}

// DeleteLogByID 根据ID删除日志记录
func DeleteLogByID(id uint) error {
	result := DB.Delete(&Logs{}, id)
	if result.Error != nil {
		return fmt.Errorf("删除日志记录失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("未找到ID为%d的日志记录", id)
	}
	return nil
}
