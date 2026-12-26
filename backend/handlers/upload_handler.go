package handlers

import (
	"io"
	"memo/config"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// safeImageExtension 只接受栅格图片 MIME 并返回固定扩展名，避免把 HTML/SVG 等可执行内容当图片静态托管。
func safeImageExtension(contentType string) (string, bool) {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return "", false
	}
	allowed := map[string]string{
		"image/jpeg": ".jpg",
		"image/jpg":  ".jpg",
		"image/png":  ".png",
		"image/gif":  ".gif",
		"image/webp": ".webp",
		"image/heic": ".heic",
		"image/heif": ".heif",
		"image/avif": ".avif",
		"image/bmp":  ".bmp",
	}
	ext, ok := allowed[strings.ToLower(mediaType)]
	return ext, ok
}

// UploadImage 上传图片
func UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请上传图片文件"})
		return
	}
	defer file.Close()

	// 验证文件类型并只从受信任的 MIME 类型推导扩展名，不信任客户端文件名后缀。
	contentType := header.Header.Get("Content-Type")
	ext, ok := safeImageExtension(contentType)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只支持 JPG、PNG、GIF、WebP、HEIC、HEIF、AVIF 或 BMP 图片"})
		return
	}

	// 生成文件名 (按日期分类)
	dateDir := time.Now().Format("20060102")
	filename := uuid.New().String() + ext
	uploadPath := filepath.Join(config.UploadDir, "images", dateDir, filename)

	// 创建目录
	if err := os.MkdirAll(filepath.Dir(uploadPath), 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建目录失败"})
		return
	}

	// 保存文件
	dst, err := os.Create(uploadPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败"})
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "写入文件失败"})
		return
	}

	// 返回访问 URL
	c.JSON(http.StatusOK, gin.H{
		"url": "/uploads/images/" + dateDir + "/" + filename,
	})
}
