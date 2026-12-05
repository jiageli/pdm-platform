package store

import (
	"context"
	"fmt"

	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/knowledge"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type seedUser struct {
	Username    string
	DisplayName string
	OrgID       model.ID
	Role        string
}

var seedOrgs = []model.OrgNode{
	{ID: 1, Name: "集团总部", Code: "HQ", Path: "/1", Level: 1, Sort: 1},
	{ID: 2, ParentID: idPtr(1), Name: "华东工厂", Code: "EAST", Path: "/1/2", Level: 2, Sort: 1},
	{ID: 3, ParentID: idPtr(1), Name: "华南工厂", Code: "SOUTH", Path: "/1/3", Level: 2, Sort: 2},
	{ID: 4, ParentID: idPtr(2), Name: "华东一号车间", Code: "EAST-WS1", Path: "/1/2/4", Level: 3, Sort: 1},
}

var seedRoles = []model.Role{
	{Code: model.RoleAdmin, Name: "管理员", Description: "全部组织读写、恢复、审计、导入导出"},
	{Code: model.RoleDeviceManager, Name: "设备管理员", Description: "本组织闭包主数据 CRUD、导入导出、审计只读"},
	{Code: model.RoleOperator, Name: "运行人员", Description: "本组织闭包主数据只读、统计只读"},
	{Code: model.RoleMaintainer, Name: "检修人员", Description: "本组织闭包主数据只读、统计只读"},
	{Code: model.RoleViewer, Name: "访客", Description: "仅本组织只读"},
}

var seedUsers = []seedUser{
	{Username: "admin", DisplayName: "系统管理员", OrgID: 1, Role: model.RoleAdmin},
	{Username: "mgr-a", DisplayName: "华东设备管理员", OrgID: 2, Role: model.RoleDeviceManager},
	{Username: "mgr-b", DisplayName: "华南设备管理员", OrgID: 3, Role: model.RoleDeviceManager},
	{Username: "operator", DisplayName: "运行人员", OrgID: 2, Role: model.RoleOperator},
	{Username: "maint", DisplayName: "检修人员", OrgID: 2, Role: model.RoleMaintainer},
	{Username: "viewer", DisplayName: "访客", OrgID: 2, Role: model.RoleViewer},
}

// Seed is idempotent. It creates the mock organization closure, the five
// roles, and the six development accounts when PDM_SEED_PASSWORD is present.
func (s *Store) Seed(ctx context.Context, password string) error {
	db := s.DB.WithContext(ctx)
	var orgCount int64
	if err := db.Model(&model.OrgNode{}).Count(&orgCount).Error; err != nil {
		return err
	}
	if orgCount == 0 {
		if err := db.Create(&seedOrgs).Error; err != nil {
			return fmt.Errorf("seed orgs: %w", err)
		}
	}
	if err := s.rebuildClosure(ctx); err != nil {
		return err
	}
	for _, r := range seedRoles {
		role := r
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&role).Error; err != nil {
			return fmt.Errorf("seed role %s: %w", role.Code, err)
		}
	}
	if err := knowledge.Seed(ctx, db, s.log); err != nil {
		return err
	}
	if password == "" {
		s.log.Warn("PDM_SEED_PASSWORD is empty: development accounts were not seeded")
		return nil
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	for _, su := range seedUsers {
		var user model.User
		err := db.Where("username = ?", su.Username).First(&user).Error
		if err != nil {
			user = model.User{
				Username: su.Username, DisplayName: su.DisplayName,
				PasswordHash: hash, Status: "ACTIVE", OrgID: su.OrgID, Version: 1,
			}
			if err := db.Create(&user).Error; err != nil {
				return fmt.Errorf("seed user %s: %w", su.Username, err)
			}
		}
		var role model.Role
		if err := db.Where("code = ?", su.Role).First(&role).Error; err != nil {
			return fmt.Errorf("seed role lookup %s: %w", su.Role, err)
		}
		link := model.UserRole{UserID: user.ID, RoleID: role.ID}
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&link).Error; err != nil {
			return fmt.Errorf("seed user role %s: %w", su.Username, err)
		}
	}
	return nil
}

func (s *Store) rebuildClosure(ctx context.Context) error {
	db := s.DB.WithContext(ctx)
	var nodes []model.OrgNode
	if err := db.Order("level asc, id asc").Find(&nodes).Error; err != nil {
		return err
	}
	byID := make(map[model.ID]model.OrgNode, len(nodes))
	for _, n := range nodes {
		byID[n.ID] = n
	}
	if err := db.Exec("DELETE FROM org_closure").Error; err != nil {
		return err
	}
	rows := make([]model.OrgClosure, 0, len(nodes)*3)
	for _, n := range nodes {
		cur := n
		depth := 0
		for {
			rows = append(rows, model.OrgClosure{AncestorID: cur.ID, DescendantID: n.ID, Depth: depth})
			if cur.ParentID == nil || *cur.ParentID == 0 {
				break
			}
			parent, ok := byID[*cur.ParentID]
			if !ok {
				break
			}
			cur = parent
			depth++
		}
	}
	if len(rows) > 0 {
		if err := db.Create(&rows).Error; err != nil {
			return fmt.Errorf("seed org closure: %w", err)
		}
	}
	return nil
}

func idPtr(v model.ID) *model.ID { return &v }
