package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

const (
	PermEquipmentRead     = "equipment:read"
	PermEquipmentWrite    = "equipment:write"
	PermEquipmentImport   = "equipment:import"
	PermEquipmentExport   = "equipment:export"
	PermEquipmentRestore  = "equipment:restore"
	PermParameterRead     = "parameter:read"
	PermParameterWrite    = "parameter:write"
	PermSensorRead        = "sensor:read"
	PermSensorWrite       = "sensor:write"
	PermPointRead         = "point:read"
	PermPointWrite        = "point:write"
	PermThresholdRead     = "threshold:read"
	PermThresholdWrite    = "threshold:write"
	PermAuditRead         = "audit:read"
	PermStatsRead         = "stats:read"
	PermOrgRead           = "org:read"
	PermTelemetryWrite    = "telemetry:write"
	PermTelemetryRead     = "telemetry:read"
	PermMonitorRead       = "monitor:read"
	PermAlarmRead         = "alarm:read"
	PermAlarmHandle       = "alarm:handle"
	PermDeviceTokenManage = "device_token:manage"

	PermHealthRead      = "health:read"
	PermArchiveRead     = "archive:read"
	PermFaultRead       = "fault:read"
	PermFaultWrite      = "fault:write"
	PermHazardRead      = "hazard:read"
	PermHazardWrite     = "hazard:write"
	PermWorkOrderRead   = "workorder:read"
	PermWorkOrderWrite  = "workorder:write"
	PermWorkOrderHandle = "workorder:handle"
	PermAiDiagnose      = "ai:diagnose"
	PermAiAsk           = "ai:ask"
	PermKnowledgeRead   = "knowledge:read"
	PermKnowledgeWrite  = "knowledge:write"

	KindDevice = "DEVICE"
)

var allPermissions = []string{
	PermEquipmentRead, PermEquipmentWrite, PermEquipmentImport, PermEquipmentExport, PermEquipmentRestore,
	PermParameterRead, PermParameterWrite,
	PermSensorRead, PermSensorWrite,
	PermPointRead, PermPointWrite,
	PermThresholdRead, PermThresholdWrite,
	PermAuditRead, PermStatsRead, PermOrgRead,
	PermTelemetryWrite, PermTelemetryRead, PermMonitorRead, PermAlarmRead, PermAlarmHandle, PermDeviceTokenManage,
	PermHealthRead, PermArchiveRead,
	PermFaultRead, PermFaultWrite, PermHazardRead, PermHazardWrite,
	PermWorkOrderRead, PermWorkOrderWrite, PermWorkOrderHandle,
	PermAiDiagnose, PermAiAsk, PermKnowledgeRead, PermKnowledgeWrite,
}

var readonlyPermissions = []string{
	PermEquipmentRead, PermParameterRead, PermSensorRead, PermPointRead, PermThresholdRead, PermStatsRead, PermOrgRead,
	PermTelemetryRead, PermMonitorRead, PermAlarmRead,
	PermHealthRead, PermArchiveRead, PermFaultRead, PermHazardRead, PermWorkOrderRead,
	PermKnowledgeRead, PermAiAsk,
}

// P0-B role matrix: OPERATOR/VIEWER read telemetry/alarms only; MAINTAINER may
// additionally handle alarms; DEVICE_MANAGER manages tokens in its closure.
var operatorPermissions = func() []string {
	out := append([]string{}, readonlyPermissions...)
	out = append(out, PermFaultWrite, PermHazardWrite, PermAiDiagnose)
	return out
}()

// MAINTAINER deliberately has no workorder:write (review #5 / OPEN-P1-03).
// It may only START/COMPLETE/CLOSE a work order assigned to itself.
var maintainerPermissions = func() []string {
	out := append([]string{}, readonlyPermissions...)
	out = append(out, PermAlarmHandle, PermFaultWrite, PermHazardWrite, PermAiDiagnose, PermWorkOrderHandle)
	return out
}()
var viewerPermissions = readonlyPermissions

// DEVICE_MANAGER gets every permission except parameter:write: the parameter
// library is a global dictionary whose writes are ADMIN-only (requirement
// §5.2 / review P1-2).
var managerPermissions = func() []string {
	out := make([]string, 0, len(allPermissions))
	for _, p := range allPermissions {
		if p != PermParameterWrite && p != PermKnowledgeWrite {
			out = append(out, p)
		}
	}
	return out
}()

var rolePermissions = map[string][]string{
	model.RoleAdmin:         allPermissions,
	model.RoleDeviceManager: managerPermissions,
	model.RoleOperator:      operatorPermissions,
	model.RoleMaintainer:    maintainerPermissions,
	model.RoleViewer:        viewerPermissions,
}

type Claims struct {
	OrgID string   `json:"orgId"`
	Roles []string `json:"roles"`
	jwt.RegisteredClaims
}

type Principal struct {
	Kind        string
	DeviceID    model.ID
	UserID      model.ID
	Username    string
	DisplayName string
	OrgID       model.ID
	Roles       []string
	Permissions []string
	JTI         string
	ExpiresAt   time.Time
}

func (p *Principal) IsDevice() bool { return p != nil && p.Kind == KindDevice }

func (p *Principal) Has(perm string) bool {
	if p == nil || p.IsDevice() {
		return false
	}
	for _, x := range p.Permissions {
		if x == perm {
			return true
		}
	}
	return false
}

func (p *Principal) IsAdmin() bool {
	if p == nil || p.IsDevice() {
		return false
	}
	for _, r := range p.Roles {
		if r == model.RoleAdmin {
			return true
		}
	}
	return false
}

// ScopeAll reports whether data scope is unrestricted (ADMIN). VIEWER is
// deliberately restricted to its own organization, not the closure.
func (p *Principal) ScopeAll() bool { return p.IsAdmin() }

func (p *Principal) IsViewerOnly() bool {
	return len(p.Roles) == 1 && p.Roles[0] == model.RoleViewer
}

type Manager struct {
	secret []byte
	ttl    time.Duration
	deny   Denylist
	now    func() time.Time
}

type Denylist interface {
	Revoke(ctx context.Context, jti string, ttl time.Duration) error
	IsRevoked(ctx context.Context, jti string) (bool, error)
}

func NewManager(secret []byte, ttl time.Duration, deny Denylist) *Manager {
	return &Manager{secret: secret, ttl: ttl, deny: deny, now: func() time.Time { return time.Now().UTC() }}
}

func (m *Manager) TTL() time.Duration { return m.ttl }

func (m *Manager) Issue(user model.User, roles []string) (string, time.Time, string, error) {
	now := m.now()
	exp := now.Add(m.ttl)
	jti, err := randomHex(16)
	if err != nil {
		return "", time.Time{}, "", err
	}
	claims := Claims{
		OrgID: user.OrgID.String(),
		Roles: roles,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)),
			ExpiresAt: jwt.NewNumericDate(exp),
			ID:        jti,
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, "", err
	}
	return signed, exp, jti, nil
}

func (m *Manager) Parse(ctx context.Context, token string) (*Principal, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method %s", t.Method.Alg())
		}
		return m.secret, nil
	}, jwt.WithExpirationRequired(), jwt.WithIssuer(""))
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.New("invalid token")
	}
	uid, err := model.ParseID(claims.Subject)
	if err != nil {
		return nil, err
	}
	orgID, err := model.ParseID(claims.OrgID)
	if err != nil {
		return nil, err
	}
	if claims.ID == "" {
		return nil, errors.New("missing jti")
	}
	if m.deny != nil {
		revoked, err := m.deny.IsRevoked(ctx, claims.ID)
		if err != nil {
			return nil, err
		}
		if revoked {
			return nil, errors.New("token revoked")
		}
	}
	perms := PermissionsFor(claims.Roles)
	exp := time.Time{}
	if claims.ExpiresAt != nil {
		exp = claims.ExpiresAt.Time
	}
	return &Principal{
		UserID: uid, OrgID: orgID, Roles: claims.Roles,
		Permissions: perms, JTI: claims.ID, ExpiresAt: exp,
	}, nil
}

func (m *Manager) Revoke(ctx context.Context, p *Principal) error {
	if m.deny == nil || p == nil {
		return nil
	}
	ttl := time.Until(p.ExpiresAt)
	if ttl <= 0 {
		return nil
	}
	return m.deny.Revoke(ctx, p.JTI, ttl)
}

func PermissionsFor(roles []string) []string {
	seen := map[string]bool{}
	for _, r := range roles {
		for _, p := range rolePermissions[r] {
			seen[p] = true
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func ValidRole(role string) bool {
	_, ok := rolePermissions[role]
	return ok
}

func RoleNames(roles []string) []string {
	out := make([]string, len(roles))
	copy(out, roles)
	return out
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func FromContext(ctx context.Context) (*Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(*Principal)
	return p, ok
}

// MenuFor returns the static P0-A menu filtered by permission codes. The
// frontend uses permission to hide unavailable actions.
func MenuFor(perms []string) []model.MenuItem {
	has := func(p string) bool {
		for _, x := range perms {
			if x == p {
				return true
			}
		}
		return false
	}
	all := []model.MenuItem{
		{ID: "dashboard", Title: "总览", Path: "/dashboard", Icon: "dashboard", Permission: PermStatsRead},
		{ID: "equipments", Title: "设备管理", Path: "/equipments", Icon: "equipment", Permission: PermEquipmentRead},
		{ID: "parameters", Title: "参数库", Path: "/parameters", Icon: "parameter", Permission: PermParameterRead},
		{ID: "sensors", Title: "传感器", Path: "/sensors", Icon: "sensor", Permission: PermSensorRead},
		{ID: "points", Title: "测点", Path: "/points", Icon: "point", Permission: PermPointRead},
		{ID: "import", Title: "导入导出", Path: "/import", Icon: "import", Permission: PermEquipmentImport},
		{ID: "audits", Title: "审计日志", Path: "/audits", Icon: "audit", Permission: PermAuditRead},
		{ID: "monitor", Title: "在线监测", Path: "/monitor", Icon: "monitor", Permission: PermMonitorRead},
		{ID: "alarms", Title: "告警中心", Path: "/alarms", Icon: "alarm", Permission: PermAlarmRead},
		{ID: "faults", Title: "故障清单", Path: "/faults", Icon: "fault", Permission: PermFaultRead},
		{ID: "hazards", Title: "隐患清单", Path: "/hazards", Icon: "hazard", Permission: PermHazardRead},
		{ID: "workorders", Title: "工单", Path: "/workorders", Icon: "workorder", Permission: PermWorkOrderRead},
		{ID: "qa", Title: "智能问答", Path: "/ai/qa", Icon: "ai", Permission: PermAiAsk},
		{ID: "knowledge", Title: "知识库", Path: "/knowledge", Icon: "knowledge", Permission: PermKnowledgeRead},
	}
	out := make([]model.MenuItem, 0, len(all))
	for _, m := range all {
		if has(m.Permission) {
			out = append(out, m)
		}
	}
	return out
}
