package handler

import (
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/storage"
	"bomaos-admin-api-go/internal/web"
)

// FilePage implements GET /api/file/page. It is a dedicated override of the
// generic CRUD page handler because file records need createUsername /
// createNickname joins and URL rewriting.
func (h *Handler) FilePage(c *gin.Context) {
	if !h.dbAvailable() {
		web.WriteFail(c, "操作失败")
		return
	}
	params := parseBaseParam(c)
	base := h.fileRecordQuery(c)
	var total int64
	// Count only the joined rows; replacing the SELECT avoids GORM emitting
	// COUNT(`a`.`*`) from the data query's a.* projection.
	if err := base.Session(&gorm.Session{}).Select("COUNT(*)").Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	query := base.Session(&gorm.Session{})
	query = web.ApplyOrder(query, h.fileOrders(c), web.OrderItem{Column: "a.create_time", Desc: true})
	query = web.Paginate(query, &params)
	var records []model.FileRecord
	if err := query.Find(&records).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	h.decorateFileRecords(c, records)
	web.WriteOK(c, web.PageResult{List: records, Count: total})
}

// FileList implements GET /api/file/list with the same rows and URL rewriting
// as FilePage, without pagination.
func (h *Handler) FileList(c *gin.Context) {
	if !h.dbAvailable() {
		web.WriteFail(c, "操作失败")
		return
	}
	query := h.fileRecordQuery(c)
	query = web.ApplyOrder(query, h.fileOrders(c), web.OrderItem{Column: "a.create_time", Desc: true})
	var records []model.FileRecord
	if err := query.Find(&records).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	h.decorateFileRecords(c, records)
	web.WriteOK(c, records)
}

// fileRecordQuery mirrors FileRecordMapper.xml selectSql.
func (h *Handler) fileRecordQuery(c *gin.Context) *gorm.DB {
	query := h.Svc.Store.DB.Table("sys_file_record AS a").
		Select("a.*").
		Joins("LEFT JOIN sys_user b ON a.create_user_id = b.user_id")
	if deleted := strings.TrimSpace(c.Query("deleted")); deleted != "" {
		query = query.Where("a.deleted = ?", deleted)
	} else {
		query = query.Where("a.deleted = 0")
	}
	query = query.Where("a.tenant_id = ?", web.TenantOrDefault(c, h.defaultTenantID()))
	if id := strings.TrimSpace(c.Query("id")); id != "" {
		query = query.Where("a.id = ?", id)
	}
	for _, field := range []string{"name", "path", "comments"} {
		if value := strings.TrimSpace(c.Query(field)); value != "" {
			query = query.Where("a."+field+" LIKE ?", "%"+value+"%")
		}
	}
	if value := strings.TrimSpace(c.Query("createUserId")); value != "" {
		query = query.Where("a.create_user_id = ?", value)
	}
	if value := strings.TrimSpace(c.Query("createUsername")); value != "" {
		query = query.Where("b.username = ?", value)
	}
	if value := strings.TrimSpace(c.Query("createNickname")); value != "" {
		query = query.Where("b.nickname LIKE ?", "%"+value+"%")
	}
	if start := strings.TrimSpace(c.Query("createTimeStart")); start != "" {
		query = query.Where("a.create_time >= ?", start)
	}
	if end := strings.TrimSpace(c.Query("createTimeEnd")); end != "" {
		query = query.Where("a.create_time <= ?", end)
	}
	return query
}

// fileOrders qualifies sort columns because sys_user also has create_time and
// some sortable columns live on the joined user table.
func (h *Handler) fileOrders(c *gin.Context) []web.OrderItem {
	params := parseBaseParam(c)
	orders := web.OrdersFromParam(&params)
	result := make([]web.OrderItem, 0, len(orders))
	for _, order := range orders {
		column := order.Column
		switch column {
		case "create_username":
			column = "b.username"
		case "create_nickname":
			column = "b.nickname"
		default:
			if !strings.Contains(column, ".") {
				column = "a." + column
			}
		}
		result = append(result, web.OrderItem{Column: column, Desc: order.Desc})
	}
	return result
}

// decorateFileRecords fills createUsername/createNickname and rewrites
// local/remote paths into url, thumbnail and downloadUrl fields.
func (h *Handler) decorateFileRecords(c *gin.Context, records []model.FileRecord) {
	h.fillCreateUsers(records)
	base := h.fileAPIBase(c)
	for i := range records {
		raw := model.StringValue(records[i].Path)
		if strings.TrimSpace(raw) == "" {
			continue
		}
		contentType := model.StringValue(records[i].ContentType)
		if storage.IsRemoteStoredPath(raw) {
			records[i].Url = web.Ptr(raw)
			records[i].DownloadUrl = web.Ptr(raw)
			if storage.IsImageContentType(contentType) {
				records[i].Thumbnail = web.Ptr(raw)
			}
			continue
		}
		relative, err := storage.NormalizeRelativePath(raw)
		if err != nil {
			continue
		}
		fileURL, thumbnailURL, downloadURL := localURLs(base, relative, contentType)
		records[i].Url = web.Ptr(fileURL)
		records[i].DownloadUrl = web.Ptr(downloadURL)
		if thumbnailURL != "" {
			records[i].Thumbnail = web.Ptr(thumbnailURL)
		}
	}
}

func (h *Handler) fillCreateUsers(records []model.FileRecord) {
	ids := make([]int, 0)
	seen := map[int]struct{}{}
	for i := range records {
		if records[i].CreateUserId == nil {
			continue
		}
		id := *records[i].CreateUserId
		if id <= 0 {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}
	var users []model.User
	err := h.Svc.Store.DB.Table("sys_user").
		Select("user_id, username, nickname").
		Where("user_id IN ?", ids).
		Find(&users).Error
	if err != nil {
		return
	}
	byID := make(map[int]model.User, len(users))
	for _, user := range users {
		byID[user.UserId] = user
	}
	for i := range records {
		if records[i].CreateUserId == nil {
			continue
		}
		user, ok := byID[*records[i].CreateUserId]
		if !ok {
			continue
		}
		records[i].CreateUsername = user.Username
		records[i].CreateNickname = user.Nickname
	}
}
