package service

import (
	"context"
	"sort"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (s *Service) OrgTree(ctx context.Context, p *auth.Principal) (model.OrgTreeResponse, *model.AppError) {
	sc, err := s.scopeFor(ctx, p)
	if err != nil {
		return model.OrgTreeResponse{}, model.NewError(500, model.CodeInternal, "读取数据范围失败")
	}
	q := s.Store.DB.WithContext(ctx).Model(&model.OrgNode{})
	if !sc.All {
		q = q.Where("id IN ?", sc.OrgIDs)
	}
	var nodes []model.OrgNode
	if err := q.Order("level asc, sort asc, id asc").Find(&nodes).Error; err != nil {
		return model.OrgTreeResponse{}, model.NewError(500, model.CodeInternal, "查询组织失败")
	}
	outMap := map[model.ID]*model.OrgNodeOut{}
	for _, n := range nodes {
		item := &model.OrgNodeOut{ID: n.ID.String(), Name: n.Name, Code: n.Code, Path: n.Path, Level: n.Level}
		if n.ParentID != nil {
			pid := n.ParentID.String()
			item.ParentID = &pid
		}
		outMap[n.ID] = item
	}
	roots := make([]model.OrgNodeOut, 0)
	for _, n := range nodes {
		item := outMap[n.ID]
		if n.ParentID != nil {
			if parent, ok := outMap[*n.ParentID]; ok {
				parent.Children = append(parent.Children, *item)
				continue
			}
		}
		roots = append(roots, *item)
	}
	return model.OrgTreeResponse{Items: roots}, nil
}

func (s *Service) Menus(p *auth.Principal) model.MenuResponse {
	return model.MenuResponse{Items: auth.MenuFor(p.Permissions)}
}

func sortIDs(ids []model.ID) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
}
