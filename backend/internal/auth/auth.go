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

	// P2 integration permissions are ADMIN-only. A platform service token
	// can never satisfy a human permission check.
	PermIntegrationRead  = "integration:read"
	PermIntegrationWrite = "integration:write"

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

var adminPermissions = func() []string {
	out := append([]string{}, allPermissions...)
	return append(out, PermIntegrationRead, PermIntegrationWrite)
}()

var rolePermissions = map[string][]string{
	model.RoleAdmin:         adminPermissions,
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

// MenuDef is the backend-owned menu catalog. P2 platform menus are mapped
// onto these stable codes; unknown platform codes are stored but never
// rendered, so an external system cannot invent an authorization surface.
type MenuDef struct {
	Code         string
	ParentCode   string
	Title        string
	Path         string
	Icon         string
	Sort         int
	Permission   string
	PlatformCode string
	Visible      bool
}

// MenuCatalog is ordered by (sort, code) and includes the platform root and
// the four functional groups required by the P2 menu contract.
func MenuCatalog() []MenuDef {
	return []MenuDef{
		{Code: "pdm", Title: "预测性维护", Icon: "pdm", Sort: 0, Permission: "", PlatformCode: "pdm", Visible: true},
		{Code: "group-monitor", ParentCode: "pdm", Title: "运行监控", Icon: "monitor", Sort: 10, Permission: "", PlatformCode: "pdm.monitor-group", Visible: true},
		{Code: "dashboard", ParentCode: "group-monitor", Title: "总览", Path: "/dashboard", Icon: "dashboard", Sort: 11, Permission: PermStatsRead, PlatformCode: "pdm.dashboard", Visible: true},
		{Code: "monitor", ParentCode: "group-monitor", Title: "在线监测", Path: "/monitor", Icon: "monitor", Sort: 12, Permission: PermMonitorRead, PlatformCode: "pdm.monitor", Visible: true},
		{Code: "alarms", ParentCode: "group-monitor", Title: "告警中心", Path: "/alarms", Icon: "alarm", Sort: 13, Permission: PermAlarmRead, PlatformCode: "pdm.alarms", Visible: true},
		{Code: "group-master", ParentCode: "pdm", Title: "主数据", Icon: "equipment", Sort: 20, Permission: "", PlatformCode: "pdm.master-group", Visible: true},
		{Code: "equipments", ParentCode: "group-master", Title: "设备管理", Path: "/equipments", Icon: "equipment", Sort: 21, Permission: PermEquipmentRead, PlatformCode: "pdm.equipments", Visible: true},
		{Code: "parameters", ParentCode: "group-master", Title: "参数库", Path: "/parameters", Icon: "parameter", Sort: 22, Permission: PermParameterRead, PlatformCode: "pdm.parameters", Visible: true},
		{Code: "sensors", ParentCode: "group-master", Title: "传感器", Path: "/sensors", Icon: "sensor", Sort: 23, Permission: PermSensorRead, PlatformCode: "pdm.sensors", Visible: true},
		{Code: "points", ParentCode: "group-master", Title: "测点", Path: "/points", Icon: "point", Sort: 24, Permission: PermPointRead, PlatformCode: "pdm.points", Visible: true},
		{Code: "import", ParentCode: "group-master", Title: "导入导出", Path: "/import", Icon: "import", Sort: 25, Permission: PermEquipmentImport, PlatformCode: "pdm.import", Visible: true},
		{Code: "group-maintenance", ParentCode: "pdm", Title: "运维闭环", Icon: "workorder", Sort: 30, Permission: "", PlatformCode: "pdm.maintenance-group", Visible: true},
		{Code: "faults", ParentCode: "group-maintenance", Title: "故障清单", Path: "/faults", Icon: "fault", Sort: 31, Permission: PermFaultRead, PlatformCode: "pdm.faults", Visible: true},
		{Code: "hazards", ParentCode: "group-maintenance", Title: "隐患清单", Path: "/hazards", Icon: "hazard", Sort: 32, Permission: PermHazardRead, PlatformCode: "pdm.hazards", Visible: true},
		{Code: "workorders", ParentCode: "group-maintenance", Title: "工单", Path: "/workorders", Icon: "workorder", Sort: 33, Permission: PermWorkOrderRead, PlatformCode: "pdm.workorders", Visible: true},
		{Code: "group-ai", ParentCode: "pdm", Title: "智能诊断", Icon: "ai", Sort: 40, Permission: "", PlatformCode: "pdm.ai-group", Visible: true},
		{Code: "qa", ParentCode: "group-ai", Title: "智能问答", Path: "/ai/qa", Icon: "ai", Sort: 41, Permission: PermAiAsk, PlatformCode: "pdm.qa", Visible: true},
		{Code: "knowledge", ParentCode: "group-ai", Title: "知识库", Path: "/knowledge", Icon: "knowledge", Sort: 42, Permission: PermKnowledgeRead, PlatformCode: "pdm.knowledge", Visible: true},
		{Code: "group-governance", ParentCode: "pdm", Title: "系统治理", Icon: "audit", Sort: 50, Permission: "", PlatformCode: "pdm.governance-group", Visible: true},
		{Code: "audits", ParentCode: "group-governance", Title: "审计日志", Path: "/audits", Icon: "audit", Sort: 51, Permission: PermAuditRead, PlatformCode: "pdm.audits", Visible: true},
	}
}

// BuildMenuTree applies permission and visibility filtering after mapping,
// then returns only roots. Children are sorted by (sort, code); the output
// never contains duplicate codes.
func BuildMenuTree(defs []MenuDef, mappings map[string]model.IntegrationMenuMapping, perms []string) []model.MenuItem {
	has := func(p string) bool {
		if p == "" {
			return true
		}
		for _, x := range perms {
			if x == p {
				return true
			}
		}
		return false
	}
	type node struct {
		def      MenuDef
		children []string
	}
	nodes := map[string]*node{}
	order := make([]string, 0, len(defs))
	for _, d := range defs {
		d.Visible = true
		if m, ok := mappings[d.Code]; ok {
			d.PlatformCode = m.PlatformCode
			d.Sort = m.Sort
			d.Visible = m.Visible
			if m.Permission != "" {
				d.Permission = m.Permission
			}
			if m.ParentCode != "" {
				d.ParentCode = m.ParentCode
			}
		}
		nodes[d.Code] = &node{def: d}
		order = append(order, d.Code)
	}
	for _, code := range order {
		n := nodes[code]
		if n.def.ParentCode != "" {
			if parent, ok := nodes[n.def.ParentCode]; ok {
				parent.children = append(parent.children, code)
			}
		}
	}
	var build func(code string) (model.MenuItem, bool)
	build = func(code string) (model.MenuItem, bool) {
		n := nodes[code]
		if n == nil || !n.def.Visible || !has(n.def.Permission) {
			return model.MenuItem{}, false
		}
		item := model.MenuItem{
			ID: code, Code: code, Title: n.def.Title, Path: n.def.Path, Icon: n.def.Icon,
			Sort: n.def.Sort, Permission: n.def.Permission, PlatformCode: n.def.PlatformCode, Visible: true,
		}
		if n.def.ParentCode != "" {
			pc := n.def.ParentCode
			item.ParentCode = &pc
		}
		children := make([]model.MenuItem, 0, len(n.children))
		for _, child := range n.children {
			if c, ok := build(child); ok {
				children = append(children, c)
			}
		}
		if n.def.Permission == "" && len(children) == 0 && n.def.ParentCode == "" {
			return item, true
		}
		if n.def.Permission == "" && len(children) == 0 {
			return model.MenuItem{}, false
		}
		item.Children = children
		return item, true
	}
	roots := make([]model.MenuItem, 0, 1)
	for _, code := range order {
		n := nodes[code]
		if n.def.ParentCode != "" {
			if _, ok := nodes[n.def.ParentCode]; ok {
				continue
			}
		}
		if item, ok := build(code); ok {
			roots = append(roots, item)
		}
	}
	return roots
}

// MenuFor keeps the historical call site working with the catalog defaults
// (used before the platform menu sync has ever run).
func MenuFor(perms []string) []model.MenuItem {
	return BuildMenuTree(MenuCatalog(), nil, perms)
}
