// Package service contains business logic. The Java application used
// MyBatis-Plus service implementations; each domain is split into a file here.
package service

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/cache"
	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/indexnow"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/repo"
	"bomaos-admin-api-go/internal/web"
)

type Service struct {
	Cfg      *config.Config
	Store    *repo.Store
	Redis    *cache.Client
	IndexNow *indexnow.Service
}

func New(cfg *config.Config, store *repo.Store, redis *cache.Client) *Service {
	var db *gorm.DB
	if store != nil {
		db = store.DB
	}
	return &Service{
		Cfg:      cfg,
		Store:    store,
		Redis:    redis,
		IndexNow: indexnow.New(cfg, db, redis),
	}
}

// GetUserByUsername loads an administrator, roles and menu authorities. The
// Java mapper explicitly filters tenant_id; a nil tenant falls back to 1 for
// this login lookup only.
func (s *Service) GetUserByUsername(username string, tenantID *int) (*model.User, error) {
	tenant := 1
	if tenantID != nil {
		tenant = *tenantID
	}
	var user model.User
	err := s.Store.DB.Where("username = ? AND tenant_id = ? AND deleted = 0", username, tenant).
		Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := s.loadUserRolesAndAuthorities(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID loads a user with roles and authorities (UserServiceImpl.getByIdRel).
func (s *Service) GetUserByID(userID int) (*model.User, error) {
	var user model.User
	err := s.Store.DB.Where("user_id = ? AND deleted = 0", userID).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := s.loadUserRolesAndAuthorities(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Service) loadUserRolesAndAuthorities(user *model.User) error {
	tenant := 1
	if user.TenantId != nil {
		tenant = *user.TenantId
	}
	var roles []model.Role
	err := s.Store.DB.Table("sys_role r").
		Select("r.*").
		Joins("JOIN sys_user_role ur ON ur.role_id = r.role_id").
		Where("ur.user_id = ? AND r.deleted = 0 AND r.tenant_id = ?", user.UserId, tenant).
		Order("r.role_id ASC").
		Find(&roles).Error
	if err != nil {
		return err
	}
	user.Roles = roles

	// RoleMenuMapper.listMenuByUserId is @InterceptorIgnore(tenantLine=true).
	var menus []model.Menu
	err = s.Store.DB.Table("sys_menu m").
		Select("m.*").
		Joins("JOIN sys_role_menu rm ON rm.menu_id = m.menu_id").
		Joins("JOIN sys_user_role ur ON ur.role_id = rm.role_id").
		Joins("JOIN sys_role r ON r.role_id = ur.role_id").
		Where("ur.user_id = ? AND r.deleted = 0 AND m.deleted = 0", user.UserId).
		Order("m.sort_number ASC").
		Find(&menus).Error
	if err != nil {
		return err
	}
	user.Authorities = menus
	if user.OrganizationId != nil {
		var org model.Organization
		if err := s.Store.DB.Table("sys_organization").
			Select("organization_name").Where("organization_id = ?", *user.OrganizationId).
			Take(&org).Error; err == nil {
			user.OrganizationName = org.OrganizationName
		}
	}
	if user.Sex != nil {
		var dict model.DictionaryData
		if err := s.Store.DB.Table("sys_dictionary_data d").
			Select("d.dict_data_name").
			Joins("JOIN sys_dictionary dict ON dict.dict_id = d.dict_id").
			Where("dict.dict_code = 'sex' AND d.dict_data_code = ?", *user.Sex).
			Take(&dict).Error; err == nil {
			user.SexName = dict.DictDataName
		}
	}
	return nil
}

// GetMemberByEmail loads a member by email and tenant. MemberMapper.selectByEmail
// is tenant-ignored but still filters the supplied tenant explicitly.
func (s *Service) GetMemberByEmail(email string, tenantID *int) (*model.Member, error) {
	tenant := 2
	if tenantID != nil {
		tenant = *tenantID
	}
	var member model.Member
	err := s.Store.DB.Where("email = ? AND tenant_id = ? AND deleted = 0", email, tenant).
		Take(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// GetMemberByID loads a member by primary key.
func (s *Service) GetMemberByID(id int) (*model.Member, error) {
	var member model.Member
	err := s.Store.DB.Where("id = ? AND deleted = 0", id).Take(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// GetMemberByIDWithStats loads a member together with the counts shown on the
// invite-rebate page. It mirrors MemberMapper.xml#selectListRel, which the Java
// memberInfo endpoint uses rather than a plain primary-key lookup.
func (s *Service) GetMemberByIDWithStats(id int, tenantID int) (*model.Member, error) {
	var member model.Member
	err := s.Store.DB.Table("sys_member a").
		Select(`a.*, COUNT(DISTINCT o.order_id) AS total_orders_count,
			COUNT(DISTINCT r.order_id) AS total_rebate_orders_count,
			ap.package_name AS agent_name, ap.package_name AS package_name,
			(SELECT COALESCE(SUM(so.total_amount), 0) FROM sys_orders so WHERE so.status != 0 AND so.member_id = a.id AND so.tenant_id = a.tenant_id)
			+ (SELECT COALESCE(SUM(sao.total_amount), 0) FROM sys_agent_orders sao WHERE sao.status != 0 AND sao.member_id = a.id AND sao.tenant_id = a.tenant_id)
			AS total_orders_amount,
			COUNT(DISTINCT sc.id) AS total_invite_count`).
		Joins("LEFT JOIN sys_orders o ON a.id = o.member_id AND o.tenant_id = a.tenant_id").
		Joins("LEFT JOIN sys_rebate_record r ON a.id = r.member_id AND o.order_id = r.order_id AND r.status = 1").
		Joins("LEFT JOIN sys_agent_package ap ON a.agent_package_id = ap.agent_id").
		Joins("LEFT JOIN sys_member_relation sr ON a.id = sr.parent_id AND sr.tenant_id = a.tenant_id").
		Joins("LEFT JOIN sys_member sc ON sc.id = sr.child_id AND sc.deleted = 0 AND sc.tenant_id = a.tenant_id").
		Where("a.id = ? AND a.deleted = 0 AND a.tenant_id = ?", id, tenantID).
		Group("a.id, ap.package_name").
		Take(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// MenuTreeForUser returns the menu tree used by GET /api/auth/menu.
func (s *Service) MenuTreeForUser(userID int) ([]model.Menu, error) {
	var menus []model.Menu
	err := s.Store.DB.Table("sys_menu m").
		Select("m.*").
		Joins("JOIN sys_role_menu rm ON rm.menu_id = m.menu_id").
		Joins("JOIN sys_user_role ur ON ur.role_id = rm.role_id").
		Joins("JOIN sys_role r ON r.role_id = ur.role_id").
		Where("ur.user_id = ? AND r.deleted = 0 AND m.deleted = 0 AND m.menu_type = 0", userID).
		Order("m.sort_number ASC").
		Find(&menus).Error
	if err != nil {
		return nil, err
	}
	return buildMenuTree(menus, 0), nil
}

func buildMenuTree(menus []model.Menu, parentID int) []model.Menu {
	result := make([]model.Menu, 0)
	for _, menu := range menus {
		pid := 0
		if menu.ParentId != nil {
			pid = *menu.ParentId
		}
		if pid != parentID {
			continue
		}
		menu.Children = buildMenuTree(menus, menu.MenuId)
		result = append(result, menu)
	}
	return result
}

// SaveLoginRecordAsync mirrors LoginRecordServiceImpl.saveAsync.
func (s *Service) SaveLoginRecordAsync(username string, loginType int, comments string, tenantID *int, meta web.RequestMetadata) {
	go func() {
		record := &model.LoginRecord{
			Username:  web.Ptr(username),
			LoginType: web.Ptr(loginType),
			Comments:  web.Ptr(comments),
			TenantId:  tenantID,
			Os:        web.Ptr(meta.OS),
			Device:    web.Ptr(meta.Device),
			Browser:   web.Ptr(meta.Browser),
			Ip:        web.Ptr(meta.IP),
		}
		if err := s.Store.DB.Table("sys_login_record").Create(record).Error; err != nil {
			slog.Warn("save login record failed", "error", err)
		}
	}()
}

// SaveOperationRecord persists an operation log entry asynchronously.
func (s *Service) SaveOperationRecord(record *model.OperationRecord) {
	if record == nil {
		return
	}
	go func() {
		if err := s.Store.DB.Table("sys_operation_record").Create(record).Error; err != nil {
			slog.Warn("save operation record failed", "error", err)
		}
	}()
}

// NormalizeUsername lowercases usernames for login throttling only; the actual
// account lookup keeps the original case like the Java mapper.
func NormalizeUsername(value string) string { return strings.ToLower(strings.TrimSpace(value)) }

// Now is a shared database-time helper.
func Now() time.Time { return time.Now().In(model.Location()) }
