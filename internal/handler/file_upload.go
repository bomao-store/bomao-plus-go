package handler

import (
	"bufio"
	"strings"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/storage"
	"bomaos-admin-api-go/internal/web"
)

// PicUpload implements POST /api/file/pic_upload. It used to proxy an external
// image host; it now stores files locally so already-deployed admin builds keep
// working without a third-party image host.
func (h *Handler) PicUpload(c *gin.Context) {
	h.handleUpload(c, false, "file", "image")
}

// UploadEasy implements POST /api/file/upload-easy. The Qiniu backend has been
// removed; this route is a local-storage compatibility alias.
func (h *Handler) UploadEasy(c *gin.Context) {
	h.handleUpload(c, false, "file")
}

// UploadConfig implements GET /api/file/upload-config. The admin uses the
// returned limits to reject oversized files before the browser starts sending
// them, which otherwise surfaces as a network error when the request body is
// capped mid-upload.
func (h *Handler) UploadConfig(c *gin.Context) {
	imageMaxMB := int64(storage.MaxUploadSize >> 20)
	if h.Cfg != nil && h.Cfg.App.ImageMaxUploadMB > 0 {
		imageMaxMB = int64(h.Cfg.App.ImageMaxUploadMB)
	}
	web.WriteOK(c, gin.H{
		"maxUploadMB":      storage.MaxUploadSize >> 20,
		"imageMaxUploadMB": imageMaxMB,
	})
}

// Upload implements POST /api/file/upload. Files are stored under
// <UPLOAD_BASE_DIR>/upload/file/yyyyMMdd/. Passing the form field type=image
// enables strict image validation; otherwise images are detected by content
// and validated automatically while other files use the generic path.
func (h *Handler) Upload(c *gin.Context) {
	// Limit before PostForm parses the multipart body; parsing first would skip
	// the MaxBytesReader protection in multipartFile.
	limitRequestBody(c, storage.MaxUploadSize+(1<<20))
	imageOnly := strings.EqualFold(strings.TrimSpace(c.PostForm("type")), "image")
	h.handleUpload(c, imageOnly, "file")
}

// UploadBase64 implements POST /api/file/upload/base64. Only
// data:image/...;base64,... payloads are accepted.
func (h *Handler) UploadBase64(c *gin.Context) {
	imageMaxBytes := int64(20 << 20)
	if h.Cfg != nil && h.Cfg.App.ImageMaxUploadMB > 0 {
		imageMaxBytes = int64(h.Cfg.App.ImageMaxUploadMB) << 20
	}
	limitRequestBody(c, imageMaxBytes/3*4+(1<<20))
	payload := c.PostForm("base64")
	fileName := c.PostForm("fileName")
	if payload == "" {
		payload = c.Query("base64")
	}
	if fileName == "" {
		fileName = c.Query("fileName")
	}
	if strings.TrimSpace(payload) == "" {
		h.uploadFail(c, storage.ErrInvalidBase64)
		return
	}
	manager := h.fileManager()
	saved, err := manager.SaveBase64(payload, fileName)
	if err != nil {
		h.uploadFail(c, err)
		return
	}
	base := h.fileAPIBase(c)
	fileURL, thumbnailURL, downloadURL := localURLs(base, saved.Path, saved.ContentType)
	displayName := strings.TrimSpace(fileName)
	if displayName == "" {
		displayName = saved.Name
	}
	record := &model.FileRecord{
		Name:        web.Ptr(displayName),
		Length:      web.Ptr(saved.Size),
		Path:        web.Ptr(saved.Path),
		Url:         web.Ptr(fileURL),
		ContentType: web.StringOrNil(saved.ContentType),
		DownloadUrl: web.Ptr(downloadURL),
	}
	if thumbnailURL != "" {
		record.Thumbnail = web.Ptr(thumbnailURL)
	}
	if err := h.persistFileRecord(c, record, func() {
		_ = manager.DeleteLocalFiles(saved.Path)
	}); err != nil {
		h.uploadFail(c, err)
		return
	}
	web.WriteOK(c, record)
}

func (h *Handler) handleUpload(c *gin.Context, imageOnly bool, fields ...string) {
	// Large uploads spill to temp files. Remove them when the request ends.
	defer func() {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
	}()
	header, err := h.multipartFile(c, fields...)
	if err != nil {
		h.uploadFail(c, err)
		return
	}
	file, err := header.Open()
	if err != nil {
		h.uploadFail(c, err)
		return
	}
	defer file.Close()

	reader := bufio.NewReaderSize(file, 64<<10)
	head, _ := reader.Peek(64 << 10)
	detected := ""
	if storage.LooksLikeSVG(head) ||
		strings.HasSuffix(strings.ToLower(strings.TrimSpace(header.Filename)), ".svg") {
		// Some exporters add a BOM, DOCTYPE, stylesheet PI or prefixed root,
		// which makes generic MIME sniffing report text/xml. SaveImageUpload
		// still validates the actual content, so an .svg suffix is safe to
		// route through the image pipeline even if sniffing fails.
		detected = "image/svg+xml"
	} else if mimeType := mimetype.Detect(head); mimeType != nil {
		detected = strings.ToLower(strings.TrimSpace(strings.Split(mimeType.String(), ";")[0]))
	}
	imageUpload := imageOnly || storage.IsSupportedImageContentType(detected)
	if imageOnly && !strings.HasPrefix(detected, "image/") {
		h.uploadFail(c, storage.ErrUnsupportedImage)
		return
	}

	manager := h.fileManager()
	base := h.fileAPIBase(c)
	displayName := strings.TrimSpace(header.Filename)

	if imageUpload {
		saved, err := manager.SaveImageUpload(header.Filename, reader, header.Size)
		if err != nil {
			h.uploadFail(c, err)
			return
		}
		if displayName == "" {
			displayName = saved.Name
		}
		fileURL, thumbnailURL, downloadURL := localURLs(base, saved.Path, saved.ContentType)
		record := &model.FileRecord{
			Name:        web.Ptr(displayName),
			Length:      web.Ptr(saved.Size),
			Path:        web.Ptr(saved.Path),
			Url:         web.Ptr(fileURL),
			ContentType: web.StringOrNil(saved.ContentType),
			DownloadUrl: web.Ptr(downloadURL),
		}
		if thumbnailURL != "" {
			record.Thumbnail = web.Ptr(thumbnailURL)
		}
		if err := h.persistFileRecord(c, record, func() {
			_ = manager.DeleteLocalFiles(saved.Path)
		}); err != nil {
			h.uploadFail(c, err)
			return
		}
		web.WriteOK(c, record)
		return
	}

	saved, err := manager.SaveUpload(header.Filename, reader, header.Size)
	if err != nil {
		h.uploadFail(c, err)
		return
	}
	if displayName == "" {
		displayName = saved.Name
	}
	fileURL, thumbnailURL, downloadURL := localURLs(base, saved.Path, saved.ContentType)
	record := &model.FileRecord{
		Name:        web.Ptr(displayName),
		Length:      web.Ptr(saved.Size),
		Path:        web.Ptr(saved.Path),
		Url:         web.Ptr(fileURL),
		ContentType: web.StringOrNil(saved.ContentType),
		DownloadUrl: web.Ptr(downloadURL),
	}
	if thumbnailURL != "" {
		record.Thumbnail = web.Ptr(thumbnailURL)
	}
	if err := h.persistFileRecord(c, record, func() {
		_ = manager.DeleteLocalFiles(saved.Path)
	}); err != nil {
		h.uploadFail(c, err)
		return
	}
	web.WriteOK(c, record)
}
