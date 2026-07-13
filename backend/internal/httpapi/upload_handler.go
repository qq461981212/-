package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// UploadHandler 文件上传（一期：图片上传到本地 UploadDir，并通过 /uploads 静态访问）
type UploadHandler struct {
	deps Dependencies
}

func NewUploadHandler(deps Dependencies) *UploadHandler {
	return &UploadHandler{deps: deps}
}

// UploadImage 上传图片
// POST /api/v1/uploads  (multipart form-data, field name: file)
func (h *UploadHandler) UploadImage(c *gin.Context) {
	if strings.TrimSpace(h.deps.UploadDir) == "" {
		Fail(c, CodeInternal, "未配置 UPLOAD_DIR")
		return
	}

	fh, err := c.FormFile("file")
	if err != nil {
		Fail(c, CodeBadRequest, "请上传文件（file）")
		return
	}
	maxBytes := h.deps.UploadMaxBytes
	if maxBytes <= 0 {
		maxBytes = 5 * 1024 * 1024
	}
	if fh.Size <= 0 || fh.Size > maxBytes {
		Fail(c, CodeBadRequest, "文件大小超出限制")
		return
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
	default:
		Fail(c, CodeBadRequest, "仅支持 jpg/jpeg/png/webp/gif")
		return
	}
	if !isAllowedImageContent(fh, ext) {
		Fail(c, CodeBadRequest, "图片内容类型不合法")
		return
	}

	// 按日期分目录，避免单目录文件过多
	now := time.Now()
	ym := now.Format("2006/01")
	relDir := filepath.Join("images", ym)

	// 随机文件名
	rb := make([]byte, 8)
	_, _ = rand.Read(rb)
	name := now.Format("150405.000000000") + "_" + hex.EncodeToString(rb) + ext

	relPath := filepath.Join(relDir, name)
	absPath := filepath.Join(h.deps.UploadDir, relPath)

	// 确保目录存在
	if err := ensureDir(filepath.Dir(absPath)); err != nil {
		Fail(c, CodeInternal, "创建目录失败")
		return
	}

	if err := c.SaveUploadedFile(fh, absPath); err != nil {
		Fail(c, CodeInternal, "保存失败")
		return
	}

	// 对外访问路径
	publicURL := "/uploads/" + filepath.ToSlash(relPath)

	OK(c, gin.H{
		"url": publicURL,
	})
}

func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

func isAllowedImageContent(fh *multipart.FileHeader, ext string) bool {
	f, err := fh.Open()
	if err != nil {
		return false
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, _ := io.ReadFull(f, buf)
	if n <= 0 {
		return false
	}
	mime := http.DetectContentType(buf[:n])
	switch ext {
	case ".jpg", ".jpeg":
		return mime == "image/jpeg"
	case ".png":
		return mime == "image/png"
	case ".webp":
		return mime == "image/webp"
	case ".gif":
		return mime == "image/gif"
	default:
		return false
	}
}
