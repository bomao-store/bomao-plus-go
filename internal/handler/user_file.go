package handler

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

func (h *Handler) userFileURLs(c *gin.Context, list []model.UserFile) {
	base := h.fileAPIBase(c)
	for i := range list {
		if list[i].Path == nil || strings.TrimSpace(*list[i].Path) == "" {
			continue
		}
		relative := escapeURLPath(strings.TrimLeft(strings.TrimSpace(*list[i].Path), "/"))
		url := base + "/" + relative
		list[i].Url = &url
		if list[i].ContentType != nil && strings.HasPrefix(*list[i].ContentType, "image/") {
			thumb := base + "/thumbnail/" + relative
			list[i].Thumbnail = &thumb
		}
		download := base + "/download/" + relative
		list[i].DownloadUrl = &download
	}
}

// UserFilePage implements GET /api/system/user-file/page.
func (h *Handler) UserFilePage(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	param := parseBaseParam(c)
	result, err := h.Svc.EntityPageWith(c, "sys_user_file", param, func(db *gorm.DB) *gorm.DB {
		return db.Where("user_id = ?", userID)
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if list, ok := result.List.([]model.UserFile); ok {
		h.userFileURLs(c, list)
		result.List = list
	}
	web.WriteOK(c, result)
}

// UserFileList implements GET /api/system/user-file.
func (h *Handler) UserFileList(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	value, err := h.Svc.EntityList(c, "sys_user_file", parseBaseParam(c))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if list, ok := value.([]model.UserFile); ok {
		filtered := make([]model.UserFile, 0, len(list))
		for _, item := range list {
			if item.UserId != nil && *item.UserId == userID {
				filtered = append(filtered, item)
			}
		}
		h.userFileURLs(c, filtered)
		value = filtered
	}
	web.WriteOK(c, value)
}

// UserFileAdd implements POST /api/system/user-file.
func (h *Handler) UserFileAdd(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	value := &model.UserFile{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	value.UserId = web.Ptr(userID)
	if value.ParentId == nil {
		value.ParentId = web.Ptr(0)
	}
	if value.IsDirectory != nil && *value.IsDirectory == 1 {
		var count int64
		h.Svc.Store.DB.Table("sys_user_file").
			Where("name = ? AND parent_id = ? AND user_id = ? AND deleted = 0",
				model.StringValue(value.Name), *value.ParentId, userID).Count(&count)
		if count > 0 {
			web.WriteFail(c, "文件夹名称已存在")
			return
		}
	}
	value.TenantId = web.Ptr(web.TenantOrDefault(c, 2))
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_user_file").Create(value).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

// UserFileUpdate implements PUT /api/system/user-file.
func (h *Handler) UserFileUpdate(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	value := &model.UserFile{}
	if _, err := web.BindJSON(c, value); err != nil || value.Id == 0 {
		web.WriteFail(c, "参数格式错误")
		return
	}
	var old model.UserFile
	if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0", value.Id).Take(&old).Error; err != nil ||
		old.UserId == nil || *old.UserId != userID {
		web.WriteFail(c, "修改失败")
		return
	}
	updates := map[string]any{"update_time": time.Now().In(model.Location())}
	if value.Name != nil {
		updates["name"] = *value.Name
	}
	if value.ParentId != nil {
		updates["parent_id"] = *value.ParentId
	}
	if len(updates) == 1 {
		web.WriteFail(c, "修改失败")
		return
	}
	if old.IsDirectory != nil && *old.IsDirectory == 1 {
		name := model.StringValue(value.Name)
		if name == "" {
			name = model.StringValue(old.Name)
		}
		parentID := model.IntValue(old.ParentId)
		if value.ParentId != nil {
			parentID = *value.ParentId
		}
		var count int64
		h.Svc.Store.DB.Table("sys_user_file").
			Where("name = ? AND parent_id = ? AND user_id = ? AND id <> ? AND deleted = 0",
				name, parentID, userID, old.Id).Count(&count)
		if count > 0 {
			web.WriteFail(c, "文件夹名称已存在")
			return
		}
	}
	if err := h.Svc.Store.DB.Table("sys_user_file").Where("id = ? AND user_id = ?", value.Id, userID).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// UserFileRemove implements DELETE /api/system/user-file/{id}.
func (h *Handler) UserFileRemove(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if err := h.Svc.Store.DB.Table("sys_user_file").Where("id = ? AND user_id = ?", c.Param("id"), userID).
		Update("deleted", 1).Error; err != nil {
		web.WriteFail(c, "删除失败")
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

// UserFileBatchRemove implements DELETE /api/system/user-file/batch.
func (h *Handler) UserFileBatchRemove(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var ids []int
	if err := c.ShouldBindJSON(&ids); err != nil {
		web.WriteFail(c, "删除失败")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_user_file").Where("id IN ? AND user_id = ?", ids, userID).
		Update("deleted", 1).Error; err != nil {
		web.WriteFail(c, "删除失败")
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}
