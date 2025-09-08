package sqlite

import (
	"errors"
	"log"
	"time"
)

// Rz 定义日志数据结构
type Rz struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt string
	UpdatedAt string
	DeletedAt string
	UUID      string `gorm:"column:uuid;not null;uniqueIndex"`
}

// TableName 指定表名
func (Rz) TableName() string {
	return "rz"
}

// CreateRz 创建单条记录
func CreateRz(uuid string) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	// 检查是否存在已删除的记录
	var existingRz Rz
	if err := tx.Unscoped().Where("uuid = ?", uuid).First(&existingRz).Error; err == nil {
		// 如果记录存在且已删除，则恢复记录
		if existingRz.DeletedAt != "" {
			currentTime := time.Now().Format("2006-01-02")
			if err := tx.Unscoped().Model(&existingRz).Updates(map[string]interface{}{
				"deleted_at": nil,
				"updated_at": currentTime,
			}).Error; err != nil {
				tx.Rollback()
				return errors.New("恢复记录失败：" + err.Error())
			}
			return tx.Commit().Error
		}
		// 如果记录存在且未删除，返回错误
		tx.Rollback()
		return errors.New("UUID已存在")
	}

	// 创建新记录
	currentTime := time.Now().Format("2006-01-02")
	rz := Rz{
		UUID:      uuid,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	}

	if err := tx.Create(&rz).Error; err != nil {
		tx.Rollback()
		return errors.New("创建记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// BatchCreateRzs 批量创建记录
func BatchCreateRzs(rzs []Rz) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	if err := tx.Create(&rzs).Error; err != nil {
		tx.Rollback()
		return errors.New("批量创建记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// UpdateRz 更新记录
func UpdateRz(id uint, uuid string) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	currentTime := time.Now().Format("2006-01-02")
	if err := tx.Model(&Rz{}).Where("id = ?", id).Updates(map[string]interface{}{
		"uuid":       uuid,
		"updated_at": currentTime,
	}).Error; err != nil {
		tx.Rollback()
		return errors.New("更新记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// DeleteRz 删除记录
func DeleteRz(id uint) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	currentTime := time.Now().Format("2006-01-02")
	if err := tx.Model(&Rz{}).Where("id = ?", id).Updates(map[string]interface{}{
		"deleted_at": currentTime,
	}).Error; err != nil {
		tx.Rollback()
		return errors.New("删除记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// GetRzByID 根据ID查询记录
func GetRzByID(id uint) (*Rz, error) {
	var rz Rz
	if err := DB.Where("id = ?", id).First(&rz).Error; err != nil {
		return nil, errors.New("查询记录失败：" + err.Error())
	}
	return &rz, nil
}

// GetRzByUUID 根据UUID查询记录
func GetRzByUUID(uuid string) (*Rz, error) {
	var rz Rz
	if err := DB.Where("uuid = ?", uuid).First(&rz).Error; err != nil {
		return nil, errors.New("查询记录失败：" + err.Error())
	}
	return &rz, nil
}

// GetAllRzs 分页查询所有记录
func GetAllRzs(page, pageSize int) ([]Rz, int64, error) {
	var rzs []Rz
	var total int64

	if err := DB.Model(&Rz{}).Count(&total).Error; err != nil {
		return nil, 0, errors.New("获取总记录数失败：" + err.Error())
	}

	offset := (page - 1) * pageSize
	if err := DB.Offset(offset).Limit(pageSize).Find(&rzs).Error; err != nil {
		return nil, 0, errors.New("查询记录列表失败：" + err.Error())
	}

	return rzs, total, nil
}

// RestoreRz 恢复已删除的记录
func RestoreRz(uuid string) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	// 检查记录是否存在且已删除
	var rz Rz
	if err := tx.Unscoped().Where("uuid = ? AND deleted_at IS NOT NULL", uuid).First(&rz).Error; err != nil {
		tx.Rollback()
		return errors.New("记录不存在或未被删除：" + err.Error())
	}

	// 恢复记录
	if err := tx.Unscoped().Model(&rz).Update("deleted_at", nil).Error; err != nil {
		tx.Rollback()
		return errors.New("恢复记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// DeleteDevice 根据UUID删除设备
func DeleteDevice(uuid string) error {
	currentTime := time.Now().Format("2006-01-02")
	result := DB.Model(&Rz{}).Where("uuid = ?", uuid).Updates(map[string]interface{}{
		"deleted_at": currentTime,
	})

	if result.Error != nil {
		return errors.New("删除设备失败：" + result.Error.Error())
	}

	if result.RowsAffected == 0 {
		return errors.New("未找到指定UUID的设备")
	}

	return nil
}

// GetActiveRzs 获取未删除的设备列表
func GetActiveRzs(page, pageSize int) ([]Rz, int64, error) {
	var rzs []Rz
	var total int64

	offset := (page - 1) * pageSize

	// 查询未删除的总记录数
	if err := DB.Model(&Rz{}).Where("deleted_at IS NULL").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询未删除的记录
	if err := DB.Where("deleted_at IS NULL").
		Offset(offset).
		Limit(pageSize).
		Find(&rzs).Error; err != nil {
		return nil, 0, err
	}

	return rzs, total, nil
}

// IsRzActive 检查指定UUID的记录是否存在且未被删除
func IsRzActive(uuid string) bool {
	var rz Rz
	result := DB.Where("uuid = ? AND (deleted_at IS NULL OR deleted_at = '')", uuid).First(&rz)
	return result.Error == nil
}

// GetNonDeletedRzs 获取未删除的设备列表（deleted_at为空或null的记录）
func GetNonDeletedRzs(page, pageSize int) ([]Rz, int64, error) {
	var rzs []Rz
	var total int64

	offset := (page - 1) * pageSize

	// 查询未删除的总记录数
	if err := DB.Model(&Rz{}).Where("deleted_at = '' OR deleted_at IS NULL").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询分页数据
	if err := DB.Where("deleted_at = '' OR deleted_at IS NULL").
		Offset(offset).
		Limit(pageSize).
		Find(&rzs).Error; err != nil {
		return nil, 0, err
	}

	return rzs, total, nil
}

// GetTotalRzCount 获取rz表中未删除的总记录数
func GetTotalRzCount() (int64, error) {
	var count int64
	if err := DB.Model(&Rz{}).Where("deleted_at IS NULL OR deleted_at = ''").Count(&count).Error; err != nil {
		return 0, errors.New("获取未删除的总记录数失败：" + err.Error())
	}
	return count, nil
}
