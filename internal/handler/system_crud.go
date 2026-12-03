package handler

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/security"
	"bomaos-admin-api-go/internal/web"
)

// UserAdd implements POST /api/system/user.
func (h *Handler) UserAdd(c *gin.Context) {
	value := &model.User{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	tenant := web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)
	if msg := h.checkUserUnique(c, value, tenant, 0); msg != "" {
		web.WriteFail(c, msg)
		return
	}
	value.Status = web.Ptr(0)
	encoded, err := security.EncodePassword(model.StringValue(value.Password))
	if err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	value.Password = web.Ptr(encoded)
	value.TenantId = web.Ptr(tenant)
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("sys_user").Create(value).Error; err != nil {
			return err
		}
		for _, role := range value.Roles {
			if role.RoleId == 0 {
				continue
			}
			row := map[string]any{"user_id": value.UserId, "role_id": role.RoleId, "tenant_id": tenant}
			if err := tx.Table("sys_user_role").Create(row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

// UserUpdate implements PUT /api/system/user.
func (h *Handler) UserUpdate(c *gin.Context) {
	value := &model.User{}
	raw, err := web.BindJSON(c, value)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if value.UserId == 0 {
		web.WriteFail(c, "缺少主键")
		return
	}
	tenant := web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)
	// UserController.update nulls username before calling updateUser.
	value.Username = nil
	if msg := h.checkUserUnique(c, value, tenant, value.UserId); msg != "" {
		web.WriteFail(c, msg)
		return
	}
	updates, err := web.UpdateMap(value, raw)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	// The Java controller nulls these before updateById.
	delete(updates, "status")
	delete(updates, "username")
	delete(updates, "password")
	delete(updates, "user_id")
	updates["update_time"] = time.Now().In(model.Location())
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("sys_user").Where("user_id = ? AND tenant_id = ? AND deleted = 0", value.UserId, tenant).
			Updates(updates).Error; err != nil {
			return err
		}
		if len(value.Roles) > 0 {
			if err := tx.Table("sys_user_role").Where("user_id = ?", value.UserId).Delete(nil).Error; err != nil {
				return err
			}
			for _, role := range value.Roles {
				if role.RoleId == 0 {
					continue
				}
				if err := tx.Table("sys_user_role").Create(map[string]any{
					"user_id": value.UserId, "role_id": role.RoleId, "tenant_id": tenant,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

func (h *Handler) checkUserUnique(c *gin.Context, value *model.User, tenant, excludeID int) string {
	checks := []struct {
		column string
		label  string
		value  *string
	}{
		{"username", "账号已存在", value.Username},
		{"phone", "手机号已存在", value.Phone},
		{"email", "邮箱已存在", value.Email},
	}
	for _, check := range checks {
		if check.value == nil || strings.TrimSpace(*check.value) == "" {
			continue
		}
		q := h.Svc.Store.DB.Table("sys_user").Where(check.column+" = ? AND tenant_id = ? AND deleted = 0",
			*check.value, tenant)
		if excludeID != 0 {
			q = q.Where("user_id <> ?", excludeID)
		}
		var count int64
		if err := q.Count(&count).Error; err == nil && count > 0 {
			return check.label
		}
	}
	return ""
}

// UserResetPassword implements PUT /api/system/user/password.
func (h *Handler) UserResetPassword(c *gin.Context) {
	var body struct {
		UserId   *int    `json:"userId"`
		Password *string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.UserId == nil ||
		strings.TrimSpace(model.StringValue(body.Password)) == "" {
		web.WriteFail(c, "参数不正确")
		return
	}
	encoded, err := security.EncodePassword(model.StringValue(body.Password))
	if err != nil {
		web.WriteFail(c, "重置失败")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_user").Where("user_id = ? AND deleted = 0", *body.UserId).
		Updates(map[string]any{"password": encoded, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "重置失败")
		return
	}
	web.WriteOKMessage(c, "重置成功", nil)
}

// UserResetPasswordBatch implements PUT /api/system/user/password/batch.
func (h *Handler) UserResetPasswordBatch(c *gin.Context) {
	var body struct {
		Ids  []int   `json:"ids"`
		Data *string `json:"data"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.Ids) == 0 {
		web.WriteFail(c, "请选择用户")
		return
	}
	if body.Data == nil {
		web.WriteFail(c, "请输入密码")
		return
	}
	encoded, err := security.EncodePassword(*body.Data)
	if err != nil {
		web.WriteFail(c, "重置失败")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_user").Where("user_id IN ?", body.Ids).
		Updates(map[string]any{"password": encoded, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "重置失败")
		return
	}
	web.WriteOKMessage(c, "重置成功", nil)
}

// UserStatusBatch implements PUT /api/system/user/status/batch.
func (h *Handler) UserStatusBatch(c *gin.Context) {
	var body struct {
		Ids  []int `json:"ids"`
		Data *int  `json:"data"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Data == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	if *body.Data != 0 && *body.Data != 1 {
		web.WriteFail(c, "状态值不正确")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_user").Where("user_id IN ?", body.Ids).
		Updates(map[string]any{"status": *body.Data, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// UserExistence implements GET /api/system/user/existence.
func (h *Handler) UserExistence(c *gin.Context) {
	field := strings.TrimSpace(c.Query("field"))
	value := strings.TrimSpace(c.Query("value"))
	id := strings.TrimSpace(c.Query("id"))
	allowed := map[string]string{"username": "username", "phone": "phone", "email": "email"}
	column, ok := allowed[field]
	if !ok || value == "" {
		web.WriteFail(c, value+"不存在")
		return
	}
	q := h.Svc.Store.DB.Table("sys_user").Where(column+" = ? AND tenant_id = ? AND deleted = 0",
		value, web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID))
	if id != "" {
		q = q.Where("user_id <> ?", id)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if count > 0 {
		web.WriteOKMessage(c, value+"已存在", nil)
		return
	}
	web.WriteFail(c, value+"不存在")
}

// UserGetRel implements GET /api/system/user/:id and attaches roles like the
// Java UserServiceImpl.getRel.
func (h *Handler) UserGetRel(c *gin.Context) {
	id, err := strconv.Atoi(strings.TrimSpace(c.Param("id")))
	if err != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var user model.User
	if err := h.Svc.Store.DB.Table("sys_user").
		Where("user_id = ? AND tenant_id = ? AND deleted = 0",
			id, web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)).
		Take(&user).Error; err != nil {
		web.WriteFail(c, "用户不存在")
		return
	}
	users := []model.User{user}
	h.attachRoles(users)
	web.WriteOK(c, users[0])
}

// UserPage and UserList attach roles, matching UserServiceImpl.pageRel/listRel.
func (h *Handler) UserPage(c *gin.Context) {
	result, err := h.Svc.EntityPage(c, "sys_user", parseBaseParam(c))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	h.attachRoles(result.List)
	web.WriteOK(c, result)
}

func (h *Handler) UserList(c *gin.Context) {
	value, err := h.Svc.EntityList(c, "sys_user", parseBaseParam(c))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	h.attachRoles(value)
	web.WriteOK(c, value)
}

func (h *Handler) attachRoles(value any) {
	users, ok := value.([]model.User)
	if !ok {
		return
	}
	for i := range users {
		var roles []model.Role
		tenant := 1
		if users[i].TenantId != nil {
			tenant = *users[i].TenantId
		}
		_ = h.Svc.Store.DB.Table("sys_role r").
			Select("r.*").
			Joins("JOIN sys_user_role ur ON ur.role_id = r.role_id").
			Where("ur.user_id = ? AND r.deleted = 0 AND r.tenant_id = ?", users[i].UserId, tenant).
			Find(&roles).Error
		users[i].Roles = roles
		if users[i].OrganizationId != nil {
			var org model.Organization
			if err := h.Svc.Store.DB.Table("sys_organization").
				Select("organization_name").Where("organization_id = ?", *users[i].OrganizationId).
				Take(&org).Error; err == nil {
				users[i].OrganizationName = org.OrganizationName
			}
		}
		if users[i].Sex != nil {
			var dict model.DictionaryData
			if err := h.Svc.Store.DB.Table("sys_dictionary_data d").
				Select("d.dict_data_name").
				Joins("JOIN sys_dictionary dict ON dict.dict_id = d.dict_id").
				Where("dict.dict_code = 'sex' AND d.dict_data_code = ?", *users[i].Sex).
				Take(&dict).Error; err == nil {
				users[i].SexName = dict.DictDataName
			}
		}
	}
}

// MenuAdd implements POST /api/system/menu.
func (h *Handler) MenuAdd(c *gin.Context) {
	value := &model.Menu{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if value.ParentId == nil {
		value.ParentId = web.Ptr(0)
	}
	value.TenantId = web.Ptr(web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID))
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_menu").Create(value).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

// OrganizationAdd implements POST /api/system/organization.
func (h *Handler) OrganizationAdd(c *gin.Context) {
	value := &model.Organization{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if value.ParentId == nil {
		value.ParentId = web.Ptr(0)
	}
	tenant := web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)
	var count int64
	h.Svc.Store.DB.Table("sys_organization").
		Where("organization_name = ? AND parent_id = ? AND tenant_id = ? AND deleted = 0",
			model.StringValue(value.OrganizationName), *value.ParentId, tenant).Count(&count)
	if count > 0 {
		web.WriteFail(c, "机构名称已存在")
		return
	}
	value.TenantId = web.Ptr(tenant)
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_organization").Create(value).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

// OrganizationUpdate includes the Java name-uniqueness check.
func (h *Handler) OrganizationUpdate(c *gin.Context) {
	value := &model.Organization{}
	raw, err := web.BindJSON(c, value)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	tenant := web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)
	if value.OrganizationName != nil {
		parentID := 0
		if value.ParentId != nil {
			parentID = *value.ParentId
		} else if value.OrganizationId != 0 {
			var existing model.Organization
			if err := h.Svc.Store.DB.Where("organization_id = ?", value.OrganizationId).Take(&existing).Error; err == nil &&
				existing.ParentId != nil {
				parentID = *existing.ParentId
			}
		}
		var count int64
		h.Svc.Store.DB.Table("sys_organization").
			Where("organization_name = ? AND parent_id = ? AND tenant_id = ? AND deleted = 0 AND organization_id <> ?",
				*value.OrganizationName, parentID, tenant, value.OrganizationId).Count(&count)
		if count > 0 {
			web.WriteFail(c, "机构名称已存在")
			return
		}
	}
	updates, err := web.UpdateMap(value, raw)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	delete(updates, "organization_id")
	updates["update_time"] = time.Now().In(model.Location())
	if err := h.Svc.Store.DB.Table("sys_organization").
		Where("organization_id = ? AND tenant_id = ? AND deleted = 0", value.OrganizationId, tenant).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// DictionaryAdd implements POST /api/system/dictionary.
func (h *Handler) DictionaryAdd(c *gin.Context) {
	value := &model.Dictionary{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if h.dictExists("dict_code", model.StringValue(value.DictCode), 0) {
		web.WriteFail(c, "字典标识已存在")
		return
	}
	if h.dictExists("dict_name", model.StringValue(value.DictName), 0) {
		web.WriteFail(c, "字典名称已存在")
		return
	}
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_dictionary").Create(value).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

func (h *Handler) dictExists(column, value string, excludeID int) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	q := h.Svc.Store.DB.Table("sys_dictionary").Where(column+" = ? AND deleted = 0", value)
	if excludeID != 0 {
		q = q.Where("dict_id <> ?", excludeID)
	}
	var count int64
	q.Count(&count)
	return count > 0
}

// DictionaryUpdate implements PUT /api/system/dictionary.
func (h *Handler) DictionaryUpdate(c *gin.Context) {
	value := &model.Dictionary{}
	raw, err := web.BindJSON(c, value)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if h.dictExists("dict_code", model.StringValue(value.DictCode), value.DictId) {
		web.WriteFail(c, "字典标识已存在")
		return
	}
	if h.dictExists("dict_name", model.StringValue(value.DictName), value.DictId) {
		web.WriteFail(c, "字典名称已存在")
		return
	}
	updates, _ := web.UpdateMap(value, raw)
	delete(updates, "dict_id")
	updates["update_time"] = time.Now().In(model.Location())
	if err := h.Svc.Store.DB.Table("sys_dictionary").Where("dict_id = ? AND deleted = 0", value.DictId).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// DictionaryDataAdd implements POST /api/system/dictionary-data.
func (h *Handler) DictionaryDataAdd(c *gin.Context) {
	value := &model.DictionaryData{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if h.dictDataExists(value, 0) {
		web.WriteFail(c, "字典数据名称已存在")
		return
	}
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_dictionary_data").Create(value).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

func (h *Handler) dictDataExists(value *model.DictionaryData, excludeID int) bool {
	q := h.Svc.Store.DB.Table("sys_dictionary_data").
		Where("dict_id = ? AND deleted = 0 AND (dict_data_code = ? OR dict_data_name = ?)",
			model.IntValue(value.DictId), model.StringValue(value.DictDataCode), model.StringValue(value.DictDataName))
	if excludeID != 0 {
		q = q.Where("dict_data_id <> ?", excludeID)
	}
	var count int64
	q.Count(&count)
	return count > 0
}

// DictionaryDataUpdate implements PUT /api/system/dictionary-data.
func (h *Handler) DictionaryDataUpdate(c *gin.Context) {
	value := &model.DictionaryData{}
	raw, err := web.BindJSON(c, value)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if h.dictDataExists(value, value.DictDataId) {
		web.WriteFail(c, "字典数据名称已存在")
		return
	}
	updates, _ := web.UpdateMap(value, raw)
	delete(updates, "dict_data_id")
	updates["update_time"] = time.Now().In(model.Location())
	if err := h.Svc.Store.DB.Table("sys_dictionary_data").Where("dict_data_id = ? AND deleted = 0", value.DictDataId).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// RoleSave implements POST /api/system/role.
func (h *Handler) RoleSave(c *gin.Context) {
	value := &model.Role{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if h.roleExists(c, "role_code", model.StringValue(value.RoleCode), 0) {
		web.WriteFail(c, "角色标识已存在")
		return
	}
	if h.roleExists(c, "role_name", model.StringValue(value.RoleName), 0) {
		web.WriteFail(c, "角色名称已存在")
		return
	}
	value.TenantId = web.Ptr(web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID))
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_role").Create(value).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

func (h *Handler) roleExists(c *gin.Context, column, value string, excludeID int) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	q := h.Svc.Store.DB.Table("sys_role").Where(column+" = ? AND tenant_id = ? AND deleted = 0",
		value, web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID))
	if excludeID != 0 {
		q = q.Where("role_id <> ?", excludeID)
	}
	var count int64
	q.Count(&count)
	return count > 0
}

// RoleUpdate implements PUT /api/system/role.
func (h *Handler) RoleUpdate(c *gin.Context) {
	value := &model.Role{}
	raw, err := web.BindJSON(c, value)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	tenant := web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)
	if value.RoleCode != nil {
		q := h.Svc.Store.DB.Table("sys_role").Where("role_code = ? AND tenant_id = ? AND deleted = 0 AND role_id <> ?",
			*value.RoleCode, tenant, value.RoleId)
		var count int64
		q.Count(&count)
		if count > 0 {
			web.WriteFail(c, "角色标识已存在")
			return
		}
	}
	if value.RoleName != nil {
		q := h.Svc.Store.DB.Table("sys_role").Where("role_name = ? AND tenant_id = ? AND deleted = 0 AND role_id <> ?",
			*value.RoleName, tenant, value.RoleId)
		var count int64
		q.Count(&count)
		if count > 0 {
			web.WriteFail(c, "角色名称已存在")
			return
		}
	}
	updates, _ := web.UpdateMap(value, raw)
	delete(updates, "role_id")
	updates["update_time"] = time.Now().In(model.Location())
	if err := h.Svc.Store.DB.Table("sys_role").Where("role_id = ? AND tenant_id = ? AND deleted = 0", value.RoleId, tenant).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// RoleMenuList implements GET /api/system/role-menu/{id}.
func (h *Handler) RoleMenuList(c *gin.Context) {
	roleID := c.Param("id")
	tenant := web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)
	var menus []model.Menu
	if err := h.Svc.Store.DB.Table("sys_menu").Where("deleted = 0 AND tenant_id = ?", tenant).
		Order("sort_number ASC").Find(&menus).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	var menuIDs []int
	h.Svc.Store.DB.Table("sys_role_menu").Where("role_id = ? AND tenant_id = ?", roleID, tenant).Pluck("menu_id", &menuIDs)
	checked := map[int]bool{}
	for _, id := range menuIDs {
		checked[id] = true
	}
	for i := range menus {
		menus[i].Checked = web.Ptr(checked[menus[i].MenuId])
	}
	web.WriteOK(c, menus)
}

// RoleMenuUpdate implements PUT /api/system/role-menu/{id}.
func (h *Handler) RoleMenuUpdate(c *gin.Context) {
	roleID := c.Param("id")
	var menuIDs []int
	if err := c.ShouldBindJSON(&menuIDs); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	tenant := web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("sys_role_menu").Where("role_id = ? AND tenant_id = ?", roleID, tenant).Delete(nil).Error; err != nil {
			return err
		}
		for _, menuID := range menuIDs {
			if err := tx.Table("sys_role_menu").Create(map[string]any{
				"role_id": roleID, "menu_id": menuID, "tenant_id": tenant,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		web.WriteFail(c, "保存失败")
		return
	}
	web.WriteOKMessage(c, "保存成功", nil)
}

// RoleMenuAdd implements POST /api/system/role-menu/{id}.
func (h *Handler) RoleMenuAdd(c *gin.Context) {
	roleID := c.Param("id")
	var menuID int
	if err := c.ShouldBindJSON(&menuID); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_role_menu").Create(map[string]any{
		"role_id": roleID, "menu_id": menuID,
		"tenant_id": web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID),
	}).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOK(c, nil)
}

// RoleMenuRemove implements DELETE /api/system/role-menu/{id}.
func (h *Handler) RoleMenuRemove(c *gin.Context) {
	roleID := c.Param("id")
	var menuID int
	if err := c.ShouldBindJSON(&menuID); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_role_menu").
		Where("role_id = ? AND menu_id = ? AND tenant_id = ?", roleID, menuID,
			web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)).Delete(nil).Error; err != nil {
		web.WriteFail(c, "删除失败")
		return
	}
	web.WriteOK(c, nil)
}

// EmailSend implements POST /api/system/email.
func (h *Handler) EmailSend(c *gin.Context) {
	value := &model.EmailRecord{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	receivers := strings.Split(model.StringValue(value.Receiver), ",")
	setting, _ := h.storeSetting()
	if err := h.sendMail(h.mailConfig(setting), receivers, model.StringValue(value.Title), model.StringValue(value.Content)); err != nil {
		web.WriteFail(c, "发送失败")
		return
	}
	value.CreateUserId = web.CurrentUserID(c)
	value.TenantId = web.Ptr(web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID))
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	_ = h.Svc.Store.DB.Table("sys_email_record").Create(value).Error
	web.WriteOKMessage(c, "发送成功", nil)
}

// DeleteAll removes every row from an audit table (batch-all endpoints).
func (h *Handler) DeleteAll(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := h.Svc.Store.DB.Table(table).
			Where("tenant_id = ?", web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)).Delete(nil).Error; err != nil {
			web.WriteFail(c, "删除失败")
			return
		}
		web.WriteOKMessage(c, "删除成功", nil)
	}
}

// BatchStatusUpdate implements PUT /.../status/batch style endpoints.
func (h *Handler) BatchStatusUpdate(table, pkColumn string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Ids  []json.Number `json:"ids"`
			Data *int          `json:"data"`
		}
		if err := c.ShouldBindJSON(&body); err != nil || body.Data == nil {
			web.WriteFail(c, "参数不正确")
			return
		}
		ids := make([]int, 0, len(body.Ids))
		for _, id := range body.Ids {
			v, _ := strconv.Atoi(id.String())
			ids = append(ids, v)
		}
		if err := h.Svc.Store.DB.Table(table).Where(pkColumn+" IN ?", ids).
			Updates(map[string]any{"status": *body.Data, "update_time": time.Now().In(model.Location())}).Error; err != nil {
			web.WriteFail(c, "修改失败")
			return
		}
		web.WriteOKMessage(c, "修改成功", nil)
	}
}
