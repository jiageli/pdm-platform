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
	ExternalID  string
}

var seedOrgs = []model.OrgNode{
	{ID: 1, Name: "集团总部", Code: "HQ", ExternalID: idStrPtr("platform-org-0001"), Path: "/1", Level: 1, Sort: 1},
	{ID: 2, ParentID: idPtr(1), Name: "华东工厂", Code: "EAST", ExternalID: idStrPtr("platform-org-0002"), Path: "/1/2", Level: 2, Sort: 1},
	{ID: 3, ParentID: idPtr(1), Name: "华南工厂", Code: "SOUTH", ExternalID: idStrPtr("platform-org-0003"), Path: "/1/3", Level: 2, Sort: 2},
	{ID: 4, ParentID: idPtr(2), Name: "华东一号车间", Code: "EAST-WS1", ExternalID: idStrPtr("platform-org-0004"), Path: "/1/2/4", Level: 3, Sort: 1},
}

var seedRoles = []model.Role{
	{Code: model.RoleAdmin, Name: "管理员", Description: "全部组织读写、恢复、审计、导入导出"},
	{Code: model.RoleDeviceManager, Name: "设备管理员", Description: "本组织闭包主数据 CRUD、导入导出、审计只读"},
	{Code: model.RoleOperator, Name: "运行人员", Description: "本组织闭包主数据只读、统计只读"},
	{Code: model.RoleMaintainer, Name: "检修人员", Description: "本组织闭包主数据只读、统计只读"},
	{Code: model.RoleViewer, Name: "访客", Description: "仅本组织只读"},
}

var seedUsers = []seedUser{
	{Username: "admin", DisplayName: "系统管理员", OrgID: 1, Role: model.RoleAdmin, ExternalID: "platform-uid-0001"},
	{Username: "mgr-a", DisplayName: "华东设备管理员", OrgID: 2, Role: model.RoleDeviceManager, ExternalID: "platform-uid-0002"},
	{Username: "mgr-b", DisplayName: "华南设备管理员", OrgID: 3, Role: model.RoleDeviceManager, ExternalID: "platform-uid-0003"},
	{Username: "operator", DisplayName: "运行人员", OrgID: 2, Role: model.RoleOperator, ExternalID: "platform-uid-0004"},
	{Username: "maint", DisplayName: "检修人员", OrgID: 2, Role: model.RoleMaintainer, ExternalID: "platform-uid-0005"},
	{Username: "viewer", DisplayName: "访客", OrgID: 2, Role: model.RoleViewer, ExternalID: "platform-uid-0006"},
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
	// Backfill platform external ids on an existing dev database (MySQL does
	// this in 000022; SQLite is AutoMigrate-only).
	for _, o := range seedOrgs {
		if o.ExternalID == nil {
			continue
		}
		if err := db.Model(&model.OrgNode{}).Where("code = ? AND external_id IS NULL", o.Code).
			Update("external_id", *o.ExternalID).Error; err != nil {
			return fmt.Errorf("backfill org external id %s: %w", o.Code, err)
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
			ext := su.ExternalID
			user = model.User{
				Username: su.Username, DisplayName: su.DisplayName,
				PasswordHash: hash, Status: "ACTIVE", OrgID: su.OrgID, Version: 1, ExternalID: &ext,
			}
			if err := db.Create(&user).Error; err != nil {
				return fmt.Errorf("seed user %s: %w", su.Username, err)
			}
		} else if user.ExternalID == nil && su.ExternalID != "" {
			ext := su.ExternalID
			if err := db.Model(&model.User{}).Where("id = ?", user.ID).Update("external_id", ext).Error; err != nil {
				return fmt.Errorf("backfill user external id %s: %w", su.Username, err)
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

func idStrPtr(v string) *string { return &v }
