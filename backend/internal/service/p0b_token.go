package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const deviceTokenPrefix = "pdm_dev_"

var ErrInvalidDeviceToken = errors.New("invalid device token")

func sha256Hex(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

// AuthenticateDeviceToken turns X-Device-Token into a write-scoped device
// principal. It never grants read permissions.
func (s *Service) AuthenticateDeviceToken(ctx context.Context, raw string) (*auth.Principal, error) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, deviceTokenPrefix) || len(raw) < len(deviceTokenPrefix)+32 {
		return nil, ErrInvalidDeviceToken
	}
	var cred model.DeviceCredential
	err := s.Store.DB.WithContext(ctx).
		Where("token_sha256 = ? AND status = ?", sha256Hex(raw), model.DeviceCredentialActive).
		First(&cred).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidDeviceToken
		}
		return nil, model.ErrDependencyUnavailable
	}
	now := time.Now().UTC()
	if !cred.ExpiresAt.After(now) {
		return nil, ErrInvalidDeviceToken
	}
	var eq model.Equipment
	if err := s.Store.DB.WithContext(ctx).Select("id").Where("id = ? AND deleted_at IS NULL", cred.EquipmentID).First(&eq).Error; err != nil {
		return nil, ErrInvalidDeviceToken
	}
	_ = s.Store.DB.WithContext(ctx).Model(&model.DeviceCredential{}).
		Where("id = ?", cred.ID).Update("last_used_at", now).Error
	return &auth.Principal{Kind: auth.KindDevice, DeviceID: cred.EquipmentID, ExpiresAt: cred.ExpiresAt}, nil
}

func (s *Service) CreateDeviceToken(ctx context.Context, p *auth.Principal, rawEqID string, in model.DeviceTokenCreateRequest, m Meta) (model.DeviceTokenCreated, *model.AppError) {
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawEqID)
	if aerr != nil {
		return model.DeviceTokenCreated{}, aerr
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 64 {
		return model.DeviceTokenCreated{}, model.FieldError("name", "LENGTH", "name 必须为 1-64 字符")
	}
	ttl := s.Cfg.DeviceTokenTTLDays
	if ttl <= 0 {
		ttl = 90
	}
	if in.TTLDays != nil {
		ttl = *in.TTLDays
	}
	if ttl < 1 || ttl > 365 {
		return model.DeviceTokenCreated{}, model.FieldError("ttlDays", "RANGE", "ttlDays 必须在 1-365 之间")
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return model.DeviceTokenCreated{}, model.NewError(500, model.CodeInternal, "生成设备 Token 失败")
	}
	plain := deviceTokenPrefix + hex.EncodeToString(buf)
	now := time.Now().UTC()
	prefix := plain
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	cred := model.DeviceCredential{
		EquipmentID: eq.ID, Name: name, TokenPrefix: prefix,
		TokenSHA256: sha256Hex(plain), Status: model.DeviceCredentialActive,
		ExpiresAt: now.AddDate(0, 0, ttl), CreatedAt: now,
	}
	m.Actor = p
	if err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&cred).Error; err != nil {
			return err
		}
		return writeAudit(tx, m, "DEVICE_TOKEN_CREATE", "device_token", cred.ID.String(), &eq.OrgID, nil, map[string]any{
			"id": cred.ID.String(), "deviceId": eq.ID.String(), "name": name,
			"tokenPrefix": cred.TokenPrefix, "expiresAt": cred.ExpiresAt.Format(time.RFC3339),
		})
	}); err != nil {
		s.Log.Error("create device token failed", "deviceId", eq.ID.String(), "error", err.Error())
		return model.DeviceTokenCreated{}, model.NewError(500, model.CodeInternal, "创建设备 Token 失败")
	}
	return model.DeviceTokenCreated{
		ID: cred.ID.String(), DeviceID: eq.ID.String(), Token: plain, Name: name,
		ExpiresAt: cred.ExpiresAt.UTC().Format(time.RFC3339), CreatedAt: cred.CreatedAt.UTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) RevokeDeviceToken(ctx context.Context, p *auth.Principal, rawEqID, rawTokenID string, m Meta) *model.AppError {
	eq, aerr := s.loadEquipmentInScope(ctx, p, rawEqID)
	if aerr != nil {
		return aerr
	}
	tokenID, aerr := pathID(rawTokenID)
	if aerr != nil {
		return aerr
	}
	m.Actor = p
	err := s.Store.Tx(ctx, func(tx *gorm.DB) error {
		var cred model.DeviceCredential
		if err := tx.Where("id = ? AND equipment_id = ?", tokenID, eq.ID).First(&cred).Error; err != nil {
			return err
		}
		before := map[string]any{"status": cred.Status, "revokedAt": cred.RevokedAt}
		if cred.Status != model.DeviceCredentialRevoked {
			now := time.Now().UTC()
			if err := tx.Model(&model.DeviceCredential{}).Where("id = ?", cred.ID).Updates(map[string]any{
				"status": model.DeviceCredentialRevoked, "revoked_at": now,
			}).Error; err != nil {
				return err
			}
			cred.Status, cred.RevokedAt = model.DeviceCredentialRevoked, &now
		}
		after := map[string]any{"status": cred.Status, "revokedAt": cred.RevokedAt}
		return writeAudit(tx, m, "DEVICE_TOKEN_REVOKE", "device_token", cred.ID.String(), &eq.OrgID, before, after)
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.NotFound("设备 Token 不存在")
		}
		return model.NewError(500, model.CodeInternal, "吊销设备 Token 失败")
	}
	return nil
}
