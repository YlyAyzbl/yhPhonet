package sqlite

import (
	"errors"
	"fmt"
	"log"

	"gorm.io/gorm"
)

// Upload 定义上传数据结构
type Upload struct {
	ID    uint   `gorm:"primarykey"`
	XLH   string `gorm:"column:xlh;not null"`
	Data  string `gorm:"column:data;type:text"`
	Fplay string `gorm:"column:fplay;type:text"`
}

// TableName 指定表名
func (Upload) TableName() string {
	return "uploads"
}

// CreateUpload 创建单条记录
func CreateUpload(xlh string, data string) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	upload := Upload{
		XLH:  xlh,
		Data: data,
	}

	if err := tx.Create(&upload).Error; err != nil {
		tx.Rollback()
		return errors.New("创建记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// BatchCreateUploads 批量创建记录
func BatchCreateUploads(uploads []Upload) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	if err := tx.Create(&uploads).Error; err != nil {
		tx.Rollback()
		return errors.New("批量创建记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// UpdateUpload 更新记录
func UpdateUpload(id uint, xlh string, data string) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	if err := tx.Model(&Upload{}).Where("id = ?", id).Updates(
		Upload{
			XLH:  xlh,
			Data: data,
		}).Error; err != nil {
		tx.Rollback()
		return errors.New("更新记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// DeleteUpload 删除记录
func DeleteUpload(id uint) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	if err := tx.Where("id = ?", id).Delete(&Upload{}).Error; err != nil {
		tx.Rollback()
		return errors.New("删除记录失败：" + err.Error())
	}

	return tx.Commit().Error
}

// GetUploadByID 根据ID查询记录
func GetUploadByID(id uint) (*Upload, error) {
	var upload Upload
	if err := DB.Where("id = ?", id).First(&upload).Error; err != nil {
		return nil, errors.New("查询记录失败：" + err.Error())
	}
	return &upload, nil
}

// GetUploadByXLH 根据XLH查询记录
func GetUploadByXLH(xlh string) (*Upload, error) {
	var upload Upload
	if err := DB.Where("xlh = ?", xlh).First(&upload).Error; err != nil {
		return nil, errors.New("查询记录失败：" + err.Error())
	}
	return &upload, nil
}

// UploadBasicInfo 用于返回基本信息的结构体
type UploadBasicInfo struct {
	ID  uint   `json:"id"`
	XLH string `json:"xlh"`
}

// GetAllUploads 获取所有上传记录的基本信息
func GetAllUploads(page, pageSize int) ([]UploadBasicInfo, int64, error) {
	var uploads []UploadBasicInfo
	var total int64

	// 计算总数
	if err := DB.Model(&Upload{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 查询分页数据，只选择 id 和 xlh 字段
	offset := (page - 1) * pageSize
	if err := DB.Model(&Upload{}).
		Select("id, xlh").
		Offset(offset).
		Limit(pageSize).
		Find(&uploads).Error; err != nil {
		return nil, 0, err
	}

	return uploads, total, nil
}

// CreateOrUpdateUpload 创建或更新记录
func CreateOrUpdateUpload(xlh string, data string, fplay string) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	// 先查询是否存在该XLH的记录
	var existingUpload Upload
	result := tx.Where("xlh = ?", xlh).First(&existingUpload)

	if result.Error == nil {
		// 记录存在，执行更新
		if err := tx.Model(&existingUpload).Updates(
			Upload{
				XLH:   xlh,
				Data:  data,
				Fplay: fplay,
			}).Error; err != nil {
			tx.Rollback()
			return errors.New("更新记录失败：" + err.Error())
		}
	} else {
		// 记录不存在，创建新记录
		newUpload := Upload{
			XLH:   xlh,
			Data:  data,
			Fplay: fplay,
		}
		if err := tx.Create(&newUpload).Error; err != nil {
			tx.Rollback()
			return errors.New("创建记录失败：" + err.Error())
		}
	}

	return tx.Commit().Error
}

// BatchCreateOrUpdateUploads 批量创建或更新记录
func BatchCreateOrUpdateUploads(uploads []Upload) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	for _, upload := range uploads {
		var existingUpload Upload
		result := tx.Where("xlh = ?", upload.XLH).First(&existingUpload)

		if result.Error == nil {
			// 记录存在，执行更新
			if err := tx.Model(&existingUpload).Updates(
				Upload{
					XLH:   upload.XLH,
					Data:  upload.Data,
					Fplay: upload.Fplay,
				}).Error; err != nil {
				tx.Rollback()
				return errors.New("更新记录失败：" + err.Error())
			}
		} else {
			// 记录不存在，创建新记录
			if err := tx.Create(&upload).Error; err != nil {
				tx.Rollback()
				return errors.New("创建记录失败：" + err.Error())
			}
		}
	}

	return tx.Commit().Error
}

// CheckXLHDataLength 检查指定XLH的数据长度是否大于3000
func CheckXLHDataLength(xlh string) (bool, error) {
	var upload Upload
	// 查询指定XLH的记录
	if err := DB.Where("xlh = ?", xlh).First(&upload).Error; err != nil {
		CreateLog(xlh, "设备票据验证失败")
		return false, errors.New("查询记录失败：" + err.Error())
	}

	// 检查数据长度是否大于3000
	return len(upload.Data) > 1500, nil
}

// GetTotalUploadsCount 获取uploads表的总条数
func GetTotalUploadsCount() (int64, error) {
	var count int64
	err := DB.Model(&Upload{}).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("获取总条数失败：%w", err)
	}
	return count, nil
}

// UpdateFplayByXLH 更新指定XLH记录的fplay字段
func UpdateFplayByXLH(xlh string, fplay string) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Println("事务回滚:", r)
		}
	}()

	// 直接更新操作，使用Where条件限制
	result := tx.Model(&Upload{}).
		Where("xlh = ?", xlh).
		Update("fplay", fplay)

	if result.Error != nil {
		tx.Rollback()
		return fmt.Errorf("更新fplay失败：%w", result.Error)
	}

	// 检查是否找到记录
	if result.RowsAffected == 0 {
		tx.Rollback()
		return errors.New("未找到对应XLH记录")
	}

	return tx.Commit().Error
}

// GetFplayByXLH 根据XLH查询fplay
func GetFplayByXLH(xlh string) (string, error) {
	var upload Upload
	if err := DB.Where("xlh = ?", xlh).Select("fplay").First(&upload).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("XLH记录不存在")
		}
		return "", fmt.Errorf("查询失败：%w", err)
	}
	return upload.Fplay, nil
}
