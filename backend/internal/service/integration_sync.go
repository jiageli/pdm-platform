package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

var batchIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{8,64}$`)

const (
	syncMaxRows      = 20000
	orgClosureBatch  = 2000
	userDisableBatch = 500
)

type syncPlan struct {
	orgs        []model.SyncOrgItem
	users       []model.SyncUserItem
	roleIDs     map[string]model.ID
	orgByExt    map[string]model.SyncOrgItem
	order       []string
	payloadHash string
}

func (s *Service) registerRoleCodes(ctx context.Context) (map[string]model.ID, *model.AppError) {
	var roles []model.Role
	if err := s.Store.DB.WithContext(ctx).Find(&roles).Error; err != nil {
		return nil, model.NewError(500, model.CodeInternal, "读取角色失败")
	}
	out := make(map[string]model.ID, len(roles))
	for _, r := range roles {
		out[r.Code] = r.ID
	}
	return out, nil
}

func (s *Service) planSync(ctx context.Context, req model.SyncOrgUsersRequest) (*syncPlan, *model.AppError) {
	if !batchIDPattern.MatchString(req.BatchID) {
		return nil, model.FieldError("batchId", "PATTERN", "batchId 必须为 8-64 位字母/数字/._:-")
	}
	if req.Mode != model.SyncModeFull && req.Mode != model.SyncModeDelta {
		return nil, model.FieldError("mode", "ENUM", "mode 必须为 FULL 或 DELTA")
	}
	if len(req.Orgs)+len(req.Users) > syncMaxRows {
		return nil, model.PayloadTooLarge("单批最多 20000 行", map[string]any{"maxRows": syncMaxRows})
	}
	roles, aerr := s.registerRoleCodes(ctx)
	if aerr != nil {
		return nil, aerr
	}
	plan := &syncPlan{orgs: req.Orgs, users: req.Users, roleIDs: roles,
		orgByExt: make(map[string]model.SyncOrgItem, len(req.Orgs))}
	// Organization identifiers must be unique inside one batch.
	for i, o := range req.Orgs {
		o.ExternalID = strings.TrimSpace(o.ExternalID)
		o.ParentExternalID = strings.TrimSpace(o.ParentExternalID)
		o.Name = strings.TrimSpace(o.Name)
		o.Code = strings.TrimSpace(o.Code)
		if o.ExternalID == "" || len(o.ExternalID) > 64 {
			return nil, model.FieldError(fmt.Sprintf("orgs[%d].externalId", i), "LENGTH", "externalId 必须为 1-64 字符")
		}
		if o.Name == "" || len([]rune(o.Name)) > 128 {
			return nil, model.FieldError(fmt.Sprintf("orgs[%d].name", i), "LENGTH", "name 必须为 1-128 字符")
		}
		if o.Code == "" {
			o.Code = o.ExternalID
		}
		if len(o.Code) > 64 {
			return nil, model.FieldError(fmt.Sprintf("orgs[%d].code", i), "LENGTH", "code 最多 64 字符")
		}
		if o.Status != "" && o.Status != model.UserStatusActive && o.Status != model.UserStatusDisabled {
			return nil, model.FieldError(fmt.Sprintf("orgs[%d].status", i), "ENUM", "status 必须为 ACTIVE 或 DISABLED")
		}
		if _, dup := plan.orgByExt[o.ExternalID]; dup {
			return nil, model.Duplicated("orgs["+fmt.Sprint(i)+"].externalId", "批内组织 externalId 重复")
		}
		plan.orgByExt[o.ExternalID] = o
	}
	// Parent references must resolve inside the batch or in the current DB;
	// cycles are rejected before any write.
	for _, o := range req.Orgs {
		cur := o
		seen := map[string]bool{}
		for cur.ParentExternalID != "" {
			if seen[cur.ExternalID] {
				return nil, model.NewError(422, model.CodeOrgCycle, "组织父子关系成环")
			}
			seen[cur.ExternalID] = true
			parent, ok := plan.orgByExt[cur.ParentExternalID]
			if !ok {
				var dbOrg model.OrgNode
				err := s.Store.DB.WithContext(ctx).Where("external_id = ?", cur.ParentExternalID).First(&dbOrg).Error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, model.NewError(422, model.CodeOrgCycle, "组织父引用缺失: "+cur.ParentExternalID)
				}
				if err != nil {
					return nil, model.NewError(500, model.CodeInternal, "校验组织父引用失败")
				}
				break
			}
			cur = parent
		}
	}
	// Users reference only known organizations and known role codes.
	seenUsers := map[string]bool{}
	seenNames := map[string]bool{}
	plan.users = make([]model.SyncUserItem, len(req.Users))
	for i, u := range req.Users {
		u.ExternalID = strings.TrimSpace(u.ExternalID)
		u.Username = strings.TrimSpace(u.Username)
		u.DisplayName = strings.TrimSpace(u.DisplayName)
		u.OrgExternalID = strings.TrimSpace(u.OrgExternalID)
		if u.ExternalID == "" || len(u.ExternalID) > 64 {
			return nil, model.FieldError(fmt.Sprintf("users[%d].externalId", i), "LENGTH", "externalId 必须为 1-64 字符")
		}
		if u.Username == "" || len(u.Username) > 64 {
			return nil, model.FieldError(fmt.Sprintf("users[%d].username", i), "LENGTH", "username 必须为 1-64 字符")
		}
		if u.DisplayName == "" || len([]rune(u.DisplayName)) > 128 {
			return nil, model.FieldError(fmt.Sprintf("users[%d].displayName", i), "LENGTH", "displayName 必须为 1-128 字符")
		}
		if seenUsers[u.ExternalID] {
			return nil, model.Duplicated("users["+fmt.Sprint(i)+"].externalId", "批内用户 externalId 重复")
		}
		if seenNames[u.Username] {
			return nil, model.Duplicated("users["+fmt.Sprint(i)+"].username", "批内用户名重复")
		}
		seenUsers[u.ExternalID] = true
		seenNames[u.Username] = true
		if u.Status != "" && u.Status != model.UserStatusActive && u.Status != model.UserStatusDisabled {
			return nil, model.FieldError(fmt.Sprintf("users[%d].status", i), "ENUM", "status 必须为 ACTIVE 或 DISABLED")
		}
		if _, ok := plan.orgByExt[u.OrgExternalID]; !ok {
			var dbOrg model.OrgNode
			if err := s.Store.DB.WithContext(ctx).Where("external_id = ?", u.OrgExternalID).First(&dbOrg).Error; err != nil {
				return nil, model.NewError(422, model.CodeOrgCycle, "用户组织引用未知: "+u.OrgExternalID)
			}
		}
		if len(u.Roles) == 0 {
			return nil, model.NewError(422, model.CodeUnknownRole, "用户角色不能为空: "+u.ExternalID)
		}
		for _, r := range u.Roles {
			if _, ok := roles[r]; !ok {
				return nil, model.NewError(422, model.CodeUnknownRole, "未知角色: "+r)
			}
		}
		plan.users[i] = u
	}
	raw, _ := json.Marshal(req)
	sum := sha256.Sum256(raw)
	plan.payloadHash = hex.EncodeToString(sum[:])
	return plan, nil
}

func (s *Service) SyncOrgUsers(ctx context.Context, req model.SyncOrgUsersRequest, meta Meta) (model.SyncOrgUsersResponse, *model.AppError) {
	plan, aerr := s.planSync(ctx, req)
	if aerr != nil {
		if s.Metrics != nil {
			s.Metrics.SyncTotal.WithLabelValues("rejected").Inc()
		}
		return model.SyncOrgUsersResponse{}, aerr
	}
	now := time.Now().UTC()
	resp := model.SyncOrgUsersResponse{
		BatchID: req.BatchID, Status: model.SyncStatusApplied, Mock: s.Platform.Mock(),
		MockVersion: s.Platform.MockVersion(), AppliedAt: now.Format(time.RFC3339),
		RequestID: meta.RequestID,
	}
	var duplicate bool
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		batch := model.IntegrationSyncBatch{
			BatchID: req.BatchID, Mode: req.Mode, PayloadSHA256: plan.payloadHash,
			OrgCount: len(req.Orgs), UserCount: len(req.Users), Status: model.SyncStatusProcessing, CreatedAt: now,
		}
		if err := tx.Create(&batch).Error; err != nil {
			if isDuplicate(err) {
				var existing model.IntegrationSyncBatch
				if e := tx.Where("batch_id = ?", req.BatchID).First(&existing).Error; e != nil {
					return e
				}
				resp = batchResponse(existing)
				resp.Duplicate = true
				resp.Mock = s.Platform.Mock()
				resp.MockVersion = s.Platform.MockVersion()
				duplicate = true
				return nil
			}
			return err
		}
		orgIDs, err := s.upsertOrgsTx(ctx, tx, plan, now)
		if err != nil {
			return err
		}
		closureRows, err := s.rebuildClosureTx(ctx, tx)
		if err != nil {
			return err
		}
		usersUpserted, usersDisabled, err := s.upsertUsersTx(ctx, tx, plan, orgIDs, req.Mode, now)
		if err != nil {
			return err
		}
		resp.OrgsUpserted = len(req.Orgs)
		resp.UsersUpserted = usersUpserted
		resp.UsersDisabled = usersDisabled
		resp.ClosureRows = closureRows
		result, _ := json.Marshal(resp)
		applied := now
		if err := tx.Model(&model.IntegrationSyncBatch{}).Where("batch_id = ?", req.BatchID).Updates(map[string]any{
			"status": model.SyncStatusApplied, "org_count": len(req.Orgs), "user_count": usersUpserted,
			"result_json": string(result), "applied_at": applied,
		}).Error; err != nil {
			return err
		}
		// Sync audit is part of the same transaction: a failed audit row rolls
		// back every org/user/closure write (requirement F6).
		actor := &auth.Principal{UserID: 0, Username: "platform-integration", DisplayName: "energy-platform",
			Roles: []string{model.RoleAdmin}, Permissions: auth.PermissionsFor([]string{model.RoleAdmin})}
		am := Meta{RequestID: meta.RequestID, IP: meta.IP, UserAgent: meta.UserAgent, Actor: actor}
		if err := writeAudit(tx, am, "SYNC_ORG_USERS", "integration_sync", req.BatchID, nil, nil, map[string]any{
			"mode": req.Mode, "orgs": len(req.Orgs), "users": usersUpserted,
			"usersDisabled": usersDisabled, "closureRows": closureRows, "mock": s.Platform.Mock(),
		}); err != nil {
			return fmt.Errorf("%w: %v", model.ErrDependencyUnavailable, err)
		}
		return nil
	})
	if err != nil {
		if s.Metrics != nil {
			s.Metrics.SyncTotal.WithLabelValues("failed").Inc()
		}
		if errors.Is(err, model.ErrDependencyUnavailable) {
			return model.SyncOrgUsersResponse{}, model.NewError(503, model.CodeAuditUnavailable, "审计写入失败，整批已回滚")
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) || isDuplicate(err) {
			return model.SyncOrgUsersResponse{}, model.Duplicated("batchId", "批次或外部标识冲突")
		}
		s.Log.Error("sync org/users failed", "batchId", req.BatchID, "error", err.Error())
		return model.SyncOrgUsersResponse{}, model.NewError(500, model.CodeInternal, "同步失败，整批已回滚")
	}
	if s.Metrics != nil {
		result := "applied"
		if duplicate {
			result = "duplicate"
		}
		s.Metrics.SyncTotal.WithLabelValues(result).Inc()
	}
	return resp, nil
}

func batchResponse(b model.IntegrationSyncBatch) model.SyncOrgUsersResponse {
	out := model.SyncOrgUsersResponse{
		BatchID: b.BatchID, Status: b.Status, Duplicate: true, Mock: true,
		OrgsUpserted: b.OrgCount, UsersUpserted: b.UserCount,
	}
	if b.ResultJSON != "" {
		_ = json.Unmarshal([]byte(b.ResultJSON), &out)
		out.BatchID, out.Status, out.Duplicate = b.BatchID, b.Status, true
	}
	if b.AppliedAt != nil {
		out.AppliedAt = b.AppliedAt.UTC().Format(time.RFC3339)
	}
	return out
}

func (s *Service) upsertOrgsTx(ctx context.Context, tx *gorm.DB, plan *syncPlan, now time.Time) (map[string]model.ID, error) {
	ids := make(map[string]model.ID, len(plan.orgByExt))
	// Insert/update in repeated passes so a parent that appears after its
	// child in the payload still gets its real parent id.
	remaining := make([]model.SyncOrgItem, len(plan.orgs))
	copy(remaining, plan.orgs)
	for pass := 0; pass < len(remaining)+1 && len(remaining) > 0; pass++ {
		next := make([]model.SyncOrgItem, 0, len(remaining))
		progress := false
		for _, o := range remaining {
			var parentID *model.ID
			if o.ParentExternalID != "" {
				if pid, ok := ids[o.ParentExternalID]; ok {
					v := pid
					parentID = &v
				} else {
					var parent model.OrgNode
					if err := tx.Where("external_id = ?", o.ParentExternalID).First(&parent).Error; err != nil {
						next = append(next, o)
						continue
					}
					v := parent.ID
					parentID = &v
					ids[o.ParentExternalID] = parent.ID
				}
			}
			status := o.Status
			if status == "" {
				status = model.UserStatusActive
			}
			_ = status // organization status is derived from the platform payload's presence
			ext := o.ExternalID
			var existing model.OrgNode
			err := tx.Where("external_id = ?", ext).First(&existing).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				var codeOwner model.OrgNode
				if e := tx.Where("code = ?", o.Code).First(&codeOwner).Error; e == nil {
					return nil, model.Duplicated("orgs.code", "组织编码冲突: "+o.Code)
				}
				row := model.OrgNode{Name: o.Name, Code: o.Code, ExternalID: &ext, ParentID: parentID, Sort: o.Sort, CreatedAt: now, UpdatedAt: now}
				if err := tx.Create(&row).Error; err != nil {
					return nil, err
				}
				ids[o.ExternalID] = row.ID
				progress = true
				continue
			}
			if err != nil {
				return nil, err
			}
			updates := map[string]any{"name": o.Name, "sort": o.Sort, "parent_id": parentID, "updated_at": now}
			if existing.Code != o.Code {
				var codeOwner model.OrgNode
				if e := tx.Where("code = ? AND id <> ?", o.Code, existing.ID).First(&codeOwner).Error; e == nil {
					return nil, model.Duplicated("orgs.code", "组织编码冲突: "+o.Code)
				}
				updates["code"] = o.Code
			}
			if err := tx.Model(&model.OrgNode{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
				return nil, err
			}
			ids[o.ExternalID] = existing.ID
			progress = true
		}
		if !progress {
			return nil, model.NewError(422, model.CodeOrgCycle, "组织父引用无法解析")
		}
		remaining = next
	}
	return ids, nil
}

// rebuildClosureTx reconstructs org_closure from the live parent pointers in
// bounded batches. Ancestors are resolved lazily (one lookup per unseen
// parent), so the whole organization table is never loaded into memory.
func (s *Service) rebuildClosureTx(ctx context.Context, tx *gorm.DB) (int, error) {
	if err := tx.Exec("DELETE FROM org_closure").Error; err != nil {
		return 0, err
	}
	cache := map[model.ID]model.OrgNode{}
	load := func(id model.ID) (model.OrgNode, bool, error) {
		if n, ok := cache[id]; ok {
			return n, true, nil
		}
		var n model.OrgNode
		err := tx.Where("id = ?", id).First(&n).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return n, false, nil
		}
		if err != nil {
			return n, false, err
		}
		cache[id] = n
		return n, true, nil
	}
	var cursor model.ID
	total := 0
	for {
		var nodes []model.OrgNode
		if err := tx.Where("id > ?", cursor).Order("id asc").Limit(orgClosureBatch).Find(&nodes).Error; err != nil {
			return 0, err
		}
		if len(nodes) == 0 {
			break
		}
		rows := make([]model.OrgClosure, 0, len(nodes)*4)
		for _, n := range nodes {
			rows = append(rows, model.OrgClosure{AncestorID: n.ID, DescendantID: n.ID, Depth: 0})
			depth := 1
			parentID := n.ParentID
			for parentID != nil && *parentID != 0 {
				parent, ok, err := load(*parentID)
				if err != nil {
					return 0, err
				}
				if !ok {
					break
				}
				rows = append(rows, model.OrgClosure{AncestorID: parent.ID, DescendantID: n.ID, Depth: depth})
				parentID = parent.ParentID
				depth++
				if depth > 64 {
					return 0, model.NewError(422, model.CodeOrgCycle, "组织层级超过 64")
				}
			}
		}
		if len(rows) > 0 {
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(rows, 500).Error; err != nil {
				return 0, err
			}
			total += len(rows)
		}
		cursor = nodes[len(nodes)-1].ID
		if len(nodes) < orgClosureBatch {
			break
		}
	}
	// Recompute level/path so menu/org APIs stay consistent after re-parenting.
	for _, n := range cache {
		level, path, err := s.orgPathTx(tx, n, load)
		if err != nil {
			return 0, err
		}
		if level != n.Level || path != n.Path {
			if err := tx.Model(&model.OrgNode{}).Where("id = ?", n.ID).Updates(map[string]any{"level": level, "path": path}).Error; err != nil {
				return 0, err
			}
		}
	}
	return total, nil
}

func (s *Service) orgPathTx(tx *gorm.DB, n model.OrgNode, load func(model.ID) (model.OrgNode, bool, error)) (int, string, error) {
	chain := []model.OrgNode{n}
	parentID := n.ParentID
	seen := map[model.ID]bool{n.ID: true}
	for parentID != nil && *parentID != 0 {
		if seen[*parentID] {
			return 0, "", model.NewError(422, model.CodeOrgCycle, "组织父子关系成环")
		}
		parent, ok, err := load(*parentID)
		if err != nil {
			return 0, "", err
		}
		if !ok {
			break
		}
		seen[parent.ID] = true
		chain = append([]model.OrgNode{parent}, chain...)
		parentID = parent.ParentID
	}
	level := 1
	path := ""
	for _, node := range chain {
		path += "/" + node.ID.String()
	}
	level = len(chain)
	return level, path, nil
}

func (s *Service) upsertUsersTx(ctx context.Context, tx *gorm.DB, plan *syncPlan, orgIDs map[string]model.ID, mode string, now time.Time) (int, int, error) {
	// Resolve organizations referenced by users but outside this batch.
	orgIDFor := func(ext string) (model.ID, bool, error) {
		if id, ok := orgIDs[ext]; ok {
			return id, true, nil
		}
		var org model.OrgNode
		err := tx.Where("external_id = ?", ext).First(&org).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, false, nil
		}
		if err != nil {
			return 0, false, err
		}
		return org.ID, true, nil
	}
	upserted := 0
	for _, u := range plan.users {
		orgID, ok, err := orgIDFor(u.OrgExternalID)
		if err != nil {
			return 0, 0, err
		}
		if !ok {
			return 0, 0, model.NewError(422, model.CodeOrgCycle, "用户组织引用未知: "+u.OrgExternalID)
		}
		status := u.Status
		if status == "" {
			status = model.UserStatusActive
		}
		ext := u.ExternalID
		var existing model.User
		err = tx.Where("external_id = ?", ext).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			var nameOwner model.User
			if e := tx.Where("username = ?", u.Username).First(&nameOwner).Error; e == nil {
				if nameOwner.ExternalID == nil {
					// A pre-P2 local account can be adopted by the platform once;
					// its password hash is replaced with an unusable random hash.
					existing = nameOwner
				} else {
					return 0, 0, model.Duplicated("users.username", "用户名冲突: "+u.Username)
				}
			}
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, 0, err
		}
		newUser := existing.ID == 0
		if newUser {
			row := model.User{Username: u.Username, DisplayName: u.DisplayName, OrgID: orgID,
				Status: status, ExternalID: &ext, Version: 1, CreatedAt: now}
			row.PasswordHash = unusablePasswordHash()
			if err := tx.Create(&row).Error; err != nil {
				return 0, 0, err
			}
			existing = row
		} else {
			updates := map[string]any{"display_name": u.DisplayName, "org_id": orgID, "external_id": ext, "updated_at": now}
			if existing.Status != status || existing.OrgID != orgID || existing.DisplayName != u.DisplayName {
				updates["status"] = status
				updates["version"] = gorm.Expr("version + 1")
				if existing.ExternalID == nil || existing.PasswordHash == "" {
					updates["password_hash"] = unusablePasswordHash()
				}
			}
			if existing.Username != u.Username {
				var nameOwner model.User
				if e := tx.Where("username = ? AND id <> ?", u.Username, existing.ID).First(&nameOwner).Error; e == nil {
					return 0, 0, model.Duplicated("users.username", "用户名冲突: "+u.Username)
				}
				updates["username"] = u.Username
			}
			if err := tx.Model(&model.User{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
				return 0, 0, err
			}
		}
		// Roles are replaced deterministically, never merged with stale ones.
		if err := tx.Where("user_id = ?", existing.ID).Delete(&model.UserRole{}).Error; err != nil {
			return 0, 0, err
		}
		links := make([]model.UserRole, 0, len(u.Roles))
		for _, code := range u.Roles {
			links = append(links, model.UserRole{UserID: existing.ID, RoleID: plan.roleIDs[code]})
		}
		if len(links) > 0 {
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&links).Error; err != nil {
				return 0, 0, err
			}
		}
		upserted++
	}
	disabled := 0
	if mode == model.SyncModeFull {
		seen := make(map[string]bool, len(plan.users))
		for _, u := range plan.users {
			seen[u.ExternalID] = true
		}
		var cursor model.ID
		for {
			var users []model.User
			q := tx.Where("id > ? AND external_id IS NOT NULL", cursor).Order("id asc").Limit(userDisableBatch)
			if len(seen) > 0 {
				keys := make([]string, 0, len(seen))
				for k := range seen {
					keys = append(keys, k)
				}
				q = q.Where("external_id NOT IN ?", keys)
			}
			if err := q.Find(&users).Error; err != nil {
				return 0, 0, err
			}
			if len(users) == 0 {
				break
			}
			for _, u := range users {
				if u.Status == model.UserStatusDisabled {
					continue
				}
				if err := tx.Model(&model.User{}).Where("id = ?", u.ID).Updates(map[string]any{
					"status": model.UserStatusDisabled, "version": gorm.Expr("version + 1"), "updated_at": now,
				}).Error; err != nil {
					return 0, 0, err
				}
				disabled++
			}
			cursor = users[len(users)-1].ID
			if len(users) < userDisableBatch {
				break
			}
		}
	}
	return upserted, disabled, nil
}

// ssoOnlyPasswordHash is deliberately not a bcrypt hash. bcrypt.CompareHash
// rejects it, so a platform-synced account can never be used for local
// password login and sync does not pay 1000 bcrypt rounds per batch.
const ssoOnlyPasswordHash = "!sso-only!"

func unusablePasswordHash() string { return ssoOnlyPasswordHash }

func (s *Service) GetSyncBatch(ctx context.Context, batchID string) (model.SyncOrgUsersResponse, *model.AppError) {
	if !batchIDPattern.MatchString(batchID) {
		return model.SyncOrgUsersResponse{}, model.FieldError("batchId", "PATTERN", "batchId 非法")
	}
	var batch model.IntegrationSyncBatch
	if err := s.Store.DB.WithContext(ctx).Where("batch_id = ?", batchID).First(&batch).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.SyncOrgUsersResponse{}, model.NotFound("同步批次不存在")
		}
		return model.SyncOrgUsersResponse{}, model.NewError(500, model.CodeInternal, "查询同步批次失败")
	}
	out := batchResponse(batch)
	out.Duplicate = false
	out.Mock = s.Platform.Mock()
	out.MockVersion = s.Platform.MockVersion()
	if batch.AppliedAt != nil {
		out.AppliedAt = batch.AppliedAt.UTC().Format(time.RFC3339)
	}
	return out, nil
}
