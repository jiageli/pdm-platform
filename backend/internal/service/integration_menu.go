package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

// SyncMenus pulls the platform tree through the adapter and upserts mappings
// by platformCode. Repeating the same pull creates zero new rows.
func (s *Service) SyncMenus(ctx context.Context, meta Meta) (model.MenuSyncResponse, *model.AppError) {
	if meta.Actor == nil {
		sys := s.systemMeta(ctx)
		sys.RequestID, sys.IP, sys.UserAgent = meta.RequestID, meta.IP, meta.UserAgent
		meta = sys
	}
	fetch, err := s.Platform.FetchMenus(ctx)
	if err != nil {
		return model.MenuSyncResponse{}, model.NewError(503, model.CodeDependencyUnavailable, "平台菜单接口不可用")
	}
	if len(fetch.Items) == 0 || len(fetch.Items) > 500 {
		return model.MenuSyncResponse{}, model.NewError(503, model.CodeDependencyUnavailable, "平台菜单为空或超过上限")
	}
	seenPlatform := map[string]bool{}
	seenCode := map[string]bool{}
	for _, it := range fetch.Items {
		if strings.TrimSpace(it.PlatformCode) == "" || strings.TrimSpace(it.Code) == "" {
			return model.MenuSyncResponse{}, model.NewError(503, model.CodeDependencyUnavailable, "平台菜单缺少 code/platformCode")
		}
		if seenPlatform[it.PlatformCode] || seenCode[it.Code] {
			return model.MenuSyncResponse{}, model.NewError(503, model.CodeDependencyUnavailable, "平台菜单 code/platformCode 重复")
		}
		seenPlatform[it.PlatformCode] = true
		seenCode[it.Code] = true
	}
	now := time.Now().UTC()
	created, updated := 0, 0
	err = s.Store.Tx(ctx, func(tx *gorm.DB) error {
		for _, it := range fetch.Items {
			var existing model.IntegrationMenuMapping
			err := tx.Where("menu_code = ?", it.Code).First(&existing).Error
			if err == nil {
				if err := tx.Model(&model.IntegrationMenuMapping{}).Where("menu_code = ?", it.Code).Updates(map[string]any{
					"platform_code": it.PlatformCode, "parent_code": it.ParentCode, "sort": it.Sort,
					"permission": it.Permission, "visible": it.Visible, "updated_at": now,
				}).Error; err != nil {
					return err
				}
				updated++
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			var platformOwner model.IntegrationMenuMapping
			if e := tx.Where("platform_code = ?", it.PlatformCode).First(&platformOwner).Error; e == nil {
				return model.Duplicated("platformCode", "platformCode 已映射到其他菜单: "+it.PlatformCode)
			}
			row := model.IntegrationMenuMapping{
				MenuCode: it.Code, PlatformCode: it.PlatformCode, ParentCode: it.ParentCode,
				Sort: it.Sort, Permission: it.Permission, Visible: it.Visible, UpdatedAt: now,
			}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
				return err
			}
			created++
		}
		return writeAudit(tx, meta, "SYNC_MENUS", "integration_menu", "platform", nil, nil, map[string]any{
			"source": fetch.Source, "mock": fetch.Mock, "synced": len(fetch.Items),
			"created": created, "updated": updated,
		})
	})
	if err != nil {
		if isDuplicate(err) {
			return model.MenuSyncResponse{}, model.Duplicated("platformCode", "菜单映射冲突")
		}
		s.Log.Error("menu sync failed", "error", err.Error())
		return model.MenuSyncResponse{}, model.NewError(500, model.CodeInternal, "菜单同步失败")
	}
	return model.MenuSyncResponse{
		Synced: len(fetch.Items), Created: created, Updated: updated,
		Source: fetch.Source, Mock: fetch.Mock, MockVersion: fetch.MockVersion,
		SyncedAt: now.Format(time.RFC3339),
	}, nil
}
