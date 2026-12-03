package handler

import (
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// RemoveFile implements DELETE /api/file/remove/:id. The row is soft-deleted
// and the original plus cached thumbnail are removed asynchronously, matching
// FileRecordServiceImpl.deleteFileAsync.
func (h *Handler) RemoveFile(c *gin.Context) {
	id, err := strconv.Atoi(strings.TrimSpace(c.Param("id")))
	if err != nil || id <= 0 || !h.dbAvailable() {
		web.WriteFail(c, "删除失败")
		return
	}
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	var record model.FileRecord
	err = h.Svc.Store.DB.Table(record.TableName()).
		Where("id = ? AND deleted = 0 AND tenant_id = ?", id, tenant).
		Take(&record).Error
	if err != nil {
		web.WriteFail(c, "删除失败")
		return
	}
	err = h.Svc.Store.DB.Table(record.TableName()).
		Where("id = ? AND deleted = 0 AND tenant_id = ?", id, tenant).
		Update("deleted", 1).Error
	if err != nil {
		web.WriteFail(c, "删除失败")
		return
	}
	h.removeStoredFilesAsync(record.Path)
	web.WriteOKMessage(c, "删除成功", nil)
}

// RemoveFileBatch implements DELETE /api/file/remove/batch. The request body is
// a JSON array of ids (the Java @RequestBody List<Integer> contract); an
// {"ids": [...]} envelope is also accepted.
func (h *Handler) RemoveFileBatch(c *gin.Context) {
	ids, err := parseIDArray(c)
	if err != nil || len(ids) == 0 || !h.dbAvailable() {
		web.WriteFail(c, "删除失败")
		return
	}
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	var records []model.FileRecord
	err = h.Svc.Store.DB.Table("sys_file_record").
		Where("id IN ? AND deleted = 0 AND tenant_id = ?", ids, tenant).
		Find(&records).Error
	if err != nil {
		web.WriteFail(c, "删除失败")
		return
	}
	err = h.Svc.Store.DB.Table("sys_file_record").
		Where("id IN ? AND deleted = 0 AND tenant_id = ?", ids, tenant).
		Update("deleted", 1).Error
	if err != nil {
		web.WriteFail(c, "删除失败")
		return
	}
	for i := range records {
		h.removeStoredFilesAsync(records[i].Path)
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

// removeStoredFilesAsync deletes the local original and thumbnail. Legacy
// external URLs are ignored by DeleteLocalFiles.
func (h *Handler) removeStoredFilesAsync(storedPath *string) {
	if storedPath == nil || strings.TrimSpace(*storedPath) == "" {
		return
	}
	value := *storedPath
	manager := h.fileManager()
	go func() {
		for _, err := range manager.DeleteLocalFiles(value) {
			slog.Warn("delete stored file failed", "path", value, "error", err)
		}
	}()
}

func parseIDArray(c *gin.Context) ([]int, error) {
	body, err := c.GetRawData()
	if err != nil {
		return nil, err
	}
	var rawIDs []json.RawMessage
	if err := json.Unmarshal(body, &rawIDs); err != nil {
		var payload struct {
			Ids []json.RawMessage `json:"ids"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil, err
		}
		rawIDs = payload.Ids
	}
	ids := make([]int, 0, len(rawIDs))
	for _, raw := range rawIDs {
		var number int
		if err := json.Unmarshal(raw, &number); err == nil {
			ids = append(ids, number)
			continue
		}
		var text string
		if err := json.Unmarshal(raw, &text); err == nil {
			if parsed, err := strconv.Atoi(strings.TrimSpace(text)); err == nil {
				ids = append(ids, parsed)
			}
		}
	}
	return ids, nil
}
