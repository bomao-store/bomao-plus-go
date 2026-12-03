package handler

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/security"
	"bomaos-admin-api-go/internal/web"
)

type userImportRow struct {
	Username     string
	Password     string
	Nickname     string
	Phone        string
	Email        string
	Organization string
	Sex          string
	Role         string
}

// UserImport implements POST /api/system/user/import. The Java version had a
// bug where rows were never appended to the batch; this implementation applies
// the documented import semantics (and is noted in the README as a fix).
func (h *Handler) UserImport(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		web.WriteFail(c, "导入失败")
		return
	}
	opened, err := file.Open()
	if err != nil {
		web.WriteFail(c, "导入失败")
		return
	}
	defer opened.Close()
	book, err := excelize.OpenReader(opened)
	if err != nil {
		web.WriteFail(c, "导入失败")
		return
	}
	defer book.Close()
	sheets := book.GetSheetList()
	if len(sheets) == 0 {
		web.WriteFail(c, "导入失败")
		return
	}
	rows, err := book.GetRows(sheets[0])
	if err != nil || len(rows) < 2 {
		web.WriteFail(c, "导入失败")
		return
	}
	header := map[string]int{}
	for i, cell := range rows[0] {
		header[strings.TrimSpace(cell)] = i
	}
	required := []string{"账号", "密码", "昵称", "手机号", "邮箱", "组织机构", "性别", "角色"}
	for _, name := range required {
		if _, ok := header[name]; !ok {
			web.WriteFail(c, "导入失败")
			return
		}
	}
	var list []userImportRow
	for _, row := range rows[1:] {
		get := func(name string) string {
			idx := header[name]
			if idx >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[idx])
		}
		item := userImportRow{
			Username: get("账号"), Password: get("密码"), Nickname: get("昵称"),
			Phone: get("手机号"), Email: get("邮箱"), Organization: get("组织机构"),
			Sex: get("性别"), Role: get("角色"),
		}
		if item.Username == "" {
			continue
		}
		list = append(list, item)
	}
	usernameSeen := map[string]bool{}
	phoneSeen := map[string]bool{}
	for _, item := range list {
		if usernameSeen[item.Username] {
			web.WriteFail(c, "账号存在重复")
			return
		}
		usernameSeen[item.Username] = true
		if item.Phone != "" {
			if phoneSeen[item.Phone] {
				web.WriteFail(c, "手机号存在重复")
				return
			}
			phoneSeen[item.Phone] = true
		}
	}
	tenant := web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)
	var existingUsernames []string
	_ = h.Svc.Store.DB.Table("sys_user").Where("tenant_id = ? AND deleted = 0", tenant).
		Where("username IN ?", keys(usernameSeen)).Pluck("username", &existingUsernames).Error
	if len(existingUsernames) > 0 {
		web.Write(c, web.FailData("账号已经存在", existingUsernames))
		return
	}
	if len(phoneSeen) > 0 {
		var existingPhones []string
		_ = h.Svc.Store.DB.Table("sys_user").Where("tenant_id = ? AND deleted = 0", tenant).
			Where("phone IN ?", keys(phoneSeen)).Pluck("phone", &existingPhones).Error
		if len(existingPhones) > 0 {
			web.Write(c, web.FailData("手机号已经存在", existingPhones))
			return
		}
	}
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		for _, item := range list {
			var role model.Role
			if err := tx.Table("sys_role").Where("role_name = ? AND tenant_id = ? AND deleted = 0",
				item.Role, tenant).Take(&role).Error; err != nil {
				return fmt.Errorf("角色不存在:%s", item.Role)
			}
			var org model.Organization
			if item.Organization != "" {
				if err := tx.Table("sys_organization").
					Where("organization_full_name = ? AND tenant_id = ? AND deleted = 0", item.Organization, tenant).
					Take(&org).Error; err != nil {
					return fmt.Errorf("机构不存在:%s", item.Organization)
				}
			}
			var sex model.DictionaryData
			if item.Sex != "" {
				if err := tx.Table("sys_dictionary_data d").
					Select("d.*").
					Joins("JOIN sys_dictionary dict ON dict.dict_id = d.dict_id").
					Where("dict.dict_code = 'sex' AND d.dict_data_name = ? AND d.deleted = 0", item.Sex).
					Take(&sex).Error; err != nil {
					return fmt.Errorf("性别不存在:%s", item.Sex)
				}
			}
			encoded, err := security.EncodePassword(item.Password)
			if err != nil {
				return err
			}
			user := model.User{
				Username: web.Ptr(item.Username), Password: web.Ptr(encoded),
				Nickname: web.Ptr(item.Nickname), Phone: web.Ptr(item.Phone), Email: web.Ptr(item.Email),
				Status: web.Ptr(0), TenantId: web.Ptr(tenant), CreateTime: model.Now(), UpdateTime: model.Now(),
			}
			if sex.DictDataCode != nil {
				user.Sex = sex.DictDataCode
			}
			if org.OrganizationId != 0 {
				user.OrganizationId = web.Ptr(org.OrganizationId)
			}
			if err := tx.Table("sys_user").Create(&user).Error; err != nil {
				return err
			}
			if role.RoleId != 0 {
				if err := tx.Table("sys_user_role").Create(map[string]any{
					"user_id": user.UserId, "role_id": role.RoleId, "tenant_id": tenant,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		slogImportError(c, err)
		web.WriteFail(c, "导入失败")
		return
	}
	web.WriteOKMessage(c, "导入成功", nil)
}

func keys(m map[string]bool) []string {
	result := make([]string, 0, len(m))
	for k := range m {
		result = append(result, k)
	}
	return result
}

func slogImportError(c *gin.Context, err error) {
	// Keep the Java contract (导入失败) while leaving the detail in the log.
	slog.Warn("user import failed", "error", err)
}
