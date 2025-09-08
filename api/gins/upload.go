package gins

import (
	"archive/zip"
	"b/api/sqlite"
	"b/utils/ResponeResult"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// UploadHandler 处理文件上传
func UploadHandler(c *gin.Context) {
	// 1. 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		fmt.Printf("获取上传文件失败: %v\n", err)
		c.JSON(400, ResponeResult.ErrorResult(err.Error()))
		return
	}
	fmt.Printf("接收到上传文件: %s\n", file.Filename)

	// 2. 创建临时目录
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	tempDir := filepath.Join("temp", timestamp)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		fmt.Printf("创建临时目录失败: %v\n", err)
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}
	fmt.Printf("创建临时目录成功: %s\n", tempDir)

	// 3. 保存zip文件
	zipPath := filepath.Join(tempDir, file.Filename)
	if err := c.SaveUploadedFile(file, zipPath); err != nil {
		fmt.Printf("保存ZIP文件失败: %v\n", err)
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}
	fmt.Printf("保存ZIP文件成功: %s\n", zipPath)

	// 4. 解压文件
	if err := unzipFile(zipPath, tempDir); err != nil {
		fmt.Printf("解压文件失败: %v\n", err)
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}
	fmt.Printf("解压文件成功\n")

	// 5. 处理plist文件
	if err := processPlistFiles(tempDir); err != nil {
		fmt.Printf("处理plist文件失败: %v\n", err)
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}
	fmt.Printf("处理plist文件成功\n")

	// 6. 清理临时文件
	defer cleanupTemp(tempDir)

	c.JSON(200, ResponeResult.OkResult(gin.H{"message": "上传成功"}))
}

// 解压文件
func unzipFile(zipPath, destDir string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		fmt.Printf("打开ZIP文件失败: %v\n", err)
		return err
	}
	defer reader.Close()

	fmt.Printf("开始解压文件...\n")
	for _, file := range reader.File {
		filePath := filepath.Join(destDir, file.Name)
		fmt.Printf("解压文件: %s\n", filePath)

		if file.FileInfo().IsDir() {
			os.MkdirAll(filePath, 0755)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			fmt.Printf("创建目录失败: %v\n", err)
			return err
		}

		dstFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			fmt.Printf("创建目标文件失败: %v\n", err)
			return err
		}

		srcFile, err := file.Open()
		if err != nil {
			dstFile.Close()
			fmt.Printf("打开源文件失败: %v\n", err)
			return err
		}

		_, err = io.Copy(dstFile, srcFile)
		srcFile.Close()
		dstFile.Close()

		if err != nil {
			fmt.Printf("复制文件内容失败: %v\n", err)
			return err
		}
	}
	fmt.Printf("文件解压完成\n")
	return nil
}

// 处理plist文件
func processPlistFiles(dir string) error {
	var uploads []sqlite.Upload
	fileCount := 0

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			fmt.Printf("遍历文件失败: %v\n", err)
			return err
		}

		if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".plist") {
			fileCount++
			fmt.Printf("处理文件: %s\n", path)

			content, err := os.ReadFile(path)
			if err != nil {
				fmt.Printf("读取文件失败 %s: %v\n", path, err)
				return fmt.Errorf("读取文件失败 %s: %v", path, err)
			}

			baseName := filepath.Base(path)
			xlh := strings.TrimSuffix(baseName, filepath.Ext(baseName))

			fmt.Printf("添加文件到上传列表: XLH=%s, 内容长度=%d\n", xlh, len(content))
			uploads = append(uploads, sqlite.Upload{
				XLH:  xlh,
				Data: string(content),
			})
		}
		return nil
	})

	if err != nil {
		fmt.Printf("遍历目录失败: %v\n", err)
		return err
	}

	fmt.Printf("找到 %d 个plist文件\n", fileCount)

	if len(uploads) > 0 {
		fmt.Printf("开始批量处理 %d 条记录\n", len(uploads))
		err := sqlite.BatchCreateOrUpdateUploads(uploads)
		if err != nil {
			fmt.Printf("批量处理失败: %v\n", err)
			return err
		}
		fmt.Printf("批量处理成功\n")
	} else {
		fmt.Printf("没有找到需要处理的文件\n")
	}

	return nil
}

// 清理临时文件
func cleanupTemp(dir string) {
	if err := os.RemoveAll(dir); err != nil {
		log.Printf("清理临时文件失败: %v", err)
	}
}

// GetUploads 获取上传记录列表
func GetUploads(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	uploads, total, err := sqlite.GetAllUploads(page, pageSize)
	if err != nil {
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}

	c.JSON(200, ResponeResult.OkResult(gin.H{
		"list":  uploads,
		"total": total,
		"page":  page,
	}))
}

// DeleteUpload 删除上传记录
func DeleteUpload(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(400, ResponeResult.ErrorResult(err.Error()))
		return
	}

	if err := sqlite.DeleteUpload(uint(id)); err != nil {
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}

	c.JSON(200, ResponeResult.OkResult(gin.H{"message": "删除成功"}))
}

// GetUploadByID 根据ID获取上传记录
func GetUploadByID(c *gin.Context) {
	xlh := c.Query("xlh")
	if xlh == "" {
		c.JSON(400, ResponeResult.ErrorResult("xlh不能为空"))
		return
	}

	upload, err := sqlite.GetUploadByXLH(xlh)
	if err != nil {
		c.JSON(500, ResponeResult.ErrorResult(err.Error()))
		return
	}

	c.JSON(200, ResponeResult.OkResult(upload))
}

func GetUploadByXLH(c *gin.Context) {
	xlh := c.Query("xlh")
	if xlh == "" {
		c.JSON(200, ResponeResult.ErrorResult("xlh不能为空"))
		return
	}

	active, err := sqlite.CheckXLHDataLength(xlh)
	if err != nil || !active {
		c.JSON(200, gin.H{"msg": xlh + "数据无效或不存在", "code": -1})
		return
	}

	c.JSON(200, gin.H{"msg": xlh + "数据有效", "code": 200})
}
