package handler

import (
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/storage"
	"bomaos-admin-api-go/internal/web"
)

// defaultTenantID returns the configured anonymous tenant.
func (h *Handler) defaultTenantID() int {
	if h.Cfg == nil {
		return web.DefaultTenantID
	}
	return h.Cfg.App.DefaultTenantID
}

// fileManager builds the storage manager for the current configuration.
func (h *Handler) fileManager() *storage.Manager {
	options := storage.Options{Location: model.Location()}
	if h.Cfg != nil {
		options.BaseDir = h.Cfg.App.UploadBaseDir
		options.UUIDName = h.Cfg.App.UploadUUIDName
		options.ThumbnailSizeKB = h.Cfg.App.ThumbnailSize
		options.OpenOfficeHome = h.Cfg.App.OpenOfficeHome
		options.Image = storage.ImageOptions{
			MaxBytes:     int64(h.Cfg.App.ImageMaxUploadMB) << 20,
			MaxDimension: h.Cfg.App.ImageMaxDimension,
			MaxPixels:    h.Cfg.App.ImageMaxPixels,
			AllowSVG:     h.Cfg.App.UploadAllowSVG,
		}
	}
	return storage.New(options)
}

// fileAPIBase is the URL prefix used for /api/file preview, thumbnail and
// download links. FILE_BASE_URL may override the request-derived host.
func (h *Handler) fileAPIBase(c *gin.Context) string {
	if h.Cfg != nil {
		if base := strings.TrimSpace(h.Cfg.App.FileBaseURL); base != "" {
			base = strings.TrimRight(base, "/")
			if strings.HasSuffix(strings.ToLower(base), "/api/file") {
				return base
			}
			return base + "/api/file"
		}
	}
	trustForwarded := false
	if h.Cfg != nil {
		trustForwarded = h.Cfg.App.TrustProxyHeaders
	}
	return web.PublicBaseURL(c, trustForwarded) + "/api/file"
}

func (h *Handler) dbAvailable() bool {
	return h.Svc != nil && h.Svc.Store != nil && h.Svc.Store.DB != nil
}

// saveFileRecord persists a sys_file_record row and fills audit/tenant fields
// like the MyBatis tenant interceptor and auto-fill handlers.
func (h *Handler) saveFileRecord(c *gin.Context, record *model.FileRecord) error {
	if record == nil {
		return errors.New("empty file record")
	}
	if !h.dbAvailable() {
		return errors.New("database is not configured")
	}
	record.TenantId = web.Ptr(web.TenantOrDefault(c, h.defaultTenantID()))
	record.CreateUserId = web.CurrentUserID(c)
	if record.Deleted == nil {
		record.Deleted = web.Ptr(0)
	}
	now := model.Now()
	if record.CreateTime == nil {
		record.CreateTime = now
	}
	if record.UpdateTime == nil {
		record.UpdateTime = now
	}
	return h.Svc.Store.DB.Table(record.TableName()).Create(record).Error
}

// persistFileRecord saves a record and removes the newly written local file if
// the database insert fails. External records have no local file to clean up.
func (h *Handler) persistFileRecord(c *gin.Context, record *model.FileRecord, cleanup func()) error {
	if err := h.saveFileRecord(c, record); err != nil {
		if cleanup != nil {
			cleanup()
		}
		return err
	}
	return nil
}

// uploadFail reproduces FileController's fail("上传失败", result).setError(...).
func (h *Handler) uploadFail(c *gin.Context, err error) {
	message := "上传失败"
	errorText := ""
	if err != nil {
		errorText = err.Error()
		switch {
		case errors.Is(err, storage.ErrFileTooLarge):
			message = "文件大小超过限制"
			errorText = fmt.Sprintf("file exceeds the %dMB limit", storage.MaxUploadSize>>20)
		case errors.Is(err, storage.ErrImageTooLarge):
			message = "文件大小超过限制"
			imageMaxMB := storage.MaxUploadSize >> 20
			if h.Cfg != nil && h.Cfg.App.ImageMaxUploadMB > 0 {
				imageMaxMB = int64(h.Cfg.App.ImageMaxUploadMB)
			}
			errorText = fmt.Sprintf("image exceeds the %dMB limit", imageMaxMB)
		case errors.Is(err, storage.ErrSVGUnsafe):
			message = "SVG 包含不安全内容（脚本、外部链接或实体声明）"
		case errors.Is(err, storage.ErrImageDimensions):
			message = "图片尺寸超过限制"
		case errors.Is(err, storage.ErrInvalidImage):
			message = "图片数据无效"
		case errors.Is(err, storage.ErrUnsupportedImage), errors.Is(err, storage.ErrUnsupportedBase64):
			message = "不支持的图片格式"
		case errors.Is(err, storage.ErrInvalidBase64):
			message = "base64 数据格式不正确"
		case errors.Is(err, storage.ErrInvalidPath):
			message = "文件名不合法"
		}
	}
	web.Write(c, web.FailData(message, nil).WithError(errorText))
}

// limitRequestBody wraps the request body with http.MaxBytesReader.
func limitRequestBody(c *gin.Context, limit int64) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
}

// multipartFile looks up the first present multipart field. PicUpload accepts
// both the historical "file" field and the upstream "image" field.
func (h *Handler) multipartFile(c *gin.Context, fields ...string) (*multipart.FileHeader, error) {
	if c.Request.MultipartForm == nil {
		limitRequestBody(c, storage.MaxUploadSize+(1<<20))
	}
	var lastErr error = http.ErrMissingFile
	for _, field := range fields {
		header, err := c.FormFile(field)
		if err == nil {
			if header.Size > storage.MaxUploadSize {
				return nil, storage.ErrFileTooLarge
			}
			return header, nil
		}
		lastErr = err
		if isBodyTooLarge(err) {
			return nil, storage.ErrFileTooLarge
		}
	}
	return nil, lastErr
}

func isBodyTooLarge(err error) bool {
	if err == nil {
		return false
	}
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		return true
	}
	return strings.Contains(err.Error(), "request body too large")
}

// localURLs builds the url/thumbnail/downloadUrl fields for a locally stored
// file record.
func localURLs(base, relative, contentType string) (fileURL, thumbnailURL, downloadURL string) {
	relative = escapeURLPath(strings.TrimLeft(relative, "/"))
	fileURL = base + "/" + relative
	downloadURL = base + "/download/" + relative
	if storage.IsImageContentType(contentType) {
		thumbnailURL = base + "/thumbnail/" + relative
	}
	return fileURL, thumbnailURL, downloadURL
}

// escapeURLPath escapes each path segment while keeping the date-directory
// separators intact, so spaces and '#' in original file names cannot truncate a
// stored URL.
func escapeURLPath(value string) string {
	parts := strings.Split(value, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

func contentDisposition(fileName string) string {
	fileName = strings.TrimSpace(fileName)
	if fileName == "" {
		fileName = "download"
	}
	value := mime.FormatMediaType("attachment", map[string]string{"filename": fileName})
	if value == "" {
		return "attachment"
	}
	return value
}
