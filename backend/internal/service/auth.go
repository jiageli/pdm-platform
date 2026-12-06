package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/jiageli/pdm-platform/backend/internal/auth"
	"github.com/jiageli/pdm-platform/backend/internal/model"
)

func (s *Service) rolesForUser(ctx context.Context, userID model.ID) ([]string, error) {
	var codes []string
	err := s.Store.DB.WithContext(ctx).Model(&model.Role{}).
		Where("id IN (?)", s.Store.DB.WithContext(ctx).Model(&model.UserRole{}).Select("role_id").Where("user_id = ?", userID)).
		Order("code asc").Pluck("code", &codes).Error
	return codes, err
}

func (s *Service) loadUser(ctx context.Context, userID model.ID) (model.User, []string, error) {
	var user model.User
	if err := s.Store.DB.WithContext(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
		return user, nil, err
	}
	roles, err := s.rolesForUser(ctx, userID)
	return user, roles, err
}

func (s *Service) userOut(ctx context.Context, user model.User, roles []string) model.UserOut {
	return model.UserOut{
		ID: user.ID.String(), Username: user.Username, DisplayName: user.DisplayName,
		OrgID: user.OrgID.String(), OrgName: s.orgName(ctx, user.OrgID), Roles: roles,
	}
}

// auditLoginFailure records every rejected local login with metadata only.
// The failure counter still increments through auditBestEffort if the audit
// row itself cannot be written; a failed authentication must never be silently
// dropped from the audit trail.
func (s *Service) auditLoginFailure(ctx context.Context, username, ip, requestID, userAgent, reason string, user *model.User) {
	actor := &auth.Principal{Kind: "USER", Username: "anonymous", DisplayName: "anonymous"}
	targetID := "0"
	var orgID *model.ID
	if user != nil {
		actor.UserID = user.ID
		actor.Username = user.Username
		actor.DisplayName = user.DisplayName
		actor.OrgID = user.OrgID
		targetID = user.ID.String()
		orgID = &user.OrgID
	}
	s.auditBestEffort(ctx, Meta{RequestID: requestID, IP: ip, UserAgent: userAgent, Actor: actor},
		"LOGIN_FAILURE", "user", targetID, orgID, nil, map[string]any{"username": username, "reason": reason})
}

func (s *Service) Login(ctx context.Context, req model.LoginRequest, ip, requestID, userAgent string) (model.Session, *model.AppError) {
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		s.auditLoginFailure(ctx, req.Username, ip, requestID, userAgent, "VALIDATION", nil)
		return model.Session{}, model.FieldError("username", "REQUIRED", "用户名和密码不能为空")
	}
	if len(req.Password) < 8 || len(req.Password) > 128 {
		s.auditLoginFailure(ctx, req.Username, ip, requestID, userAgent, "VALIDATION", nil)
		return model.Session{}, model.FieldError("password", "LENGTH", "密码长度必须为 8-128")
	}
	if s.Store.Cache != nil && ip != "" {
		if n, err := s.Store.Cache.Incr(ctx, "pdm:login:"+ip, time.Minute); err == nil && int(n) > s.Cfg.LoginRateLimit {
			s.auditLoginFailure(ctx, req.Username, ip, requestID, userAgent, "RATE_LIMITED", nil)
			return model.Session{}, &model.AppError{Status: 429, Code: model.CodeTooManyRequests, Message: "登录尝试过于频繁，请稍后再试"}
		}
	}
	var user model.User
	err := s.Store.DB.WithContext(ctx).Where("username = ?", req.Username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.auditLoginFailure(ctx, req.Username, ip, requestID, userAgent, "UNKNOWN_USER", nil)
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	if err != nil {
		s.auditLoginFailure(ctx, req.Username, ip, requestID, userAgent, "DEPENDENCY", nil)
		return model.Session{}, model.NewError(500, model.CodeInternal, "登录失败")
	}
	if user.Status != "" && user.Status != "ACTIVE" {
		s.auditLoginFailure(ctx, req.Username, ip, requestID, userAgent, "DISABLED", &user)
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		s.auditLoginFailure(ctx, req.Username, ip, requestID, userAgent, "BAD_PASSWORD", &user)
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	roles, err := s.rolesForUser(ctx, user.ID)
	if err != nil {
		s.auditLoginFailure(ctx, req.Username, ip, requestID, userAgent, "ROLE_LOAD", &user)
		return model.Session{}, model.NewError(500, model.CodeInternal, "读取用户角色失败")
	}
	m := Meta{RequestID: requestID, IP: ip, UserAgent: userAgent, Actor: &auth.Principal{
		UserID: user.ID, Username: user.Username, DisplayName: user.DisplayName, OrgID: user.OrgID, Roles: roles,
	}}
	if aerr := s.auditSecure(ctx, m, "LOGIN_SUCCESS", "user", user.ID.String(), &user.OrgID, nil, map[string]any{"username": user.Username}); aerr != nil {
		return model.Session{}, aerr
	}
	token, exp, _, err := s.Auth.Issue(user, roles)
	if err != nil {
		return model.Session{}, model.NewError(500, model.CodeInternal, "签发令牌失败")
	}
	perms := auth.PermissionsFor(roles)
	return model.Session{
		Token: token, ExpiresAt: exp.UTC().Format(time.RFC3339),
		User: s.userOut(ctx, user, roles), Permissions: perms, Menus: s.menuSnapshot(ctx, &auth.Principal{Permissions: perms}),
	}, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (*auth.Principal, error) {
	p, err := s.Auth.Parse(ctx, token)
	if err != nil {
		return nil, err
	}
	user, roles, err := s.loadUser(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	if user.Status != "" && user.Status != "ACTIVE" {
		return nil, errors.New("user disabled")
	}
	p.Username = user.Username
	p.DisplayName = user.DisplayName
	p.OrgID = user.OrgID
	p.Roles = roles
	p.Permissions = auth.PermissionsFor(roles)
	return p, nil
}

func (s *Service) Me(ctx context.Context, p *auth.Principal) (model.MeResponse, *model.AppError) {
	user, roles, err := s.loadUser(ctx, p.UserID)
	if err != nil {
		return model.MeResponse{}, model.NewError(500, model.CodeInternal, "读取用户失败")
	}
	perms := auth.PermissionsFor(roles)
	menus, err := s.menusFor(ctx, p)
	if err != nil {
		return model.MeResponse{}, model.NewError(500, model.CodeInternal, "读取菜单失败")
	}
	return model.MeResponse{User: s.userOut(ctx, user, roles), Permissions: perms, Menus: menus}, nil
}

func (s *Service) Logout(ctx context.Context, p *auth.Principal) *model.AppError {
	if err := s.Auth.Revoke(ctx, p); err != nil {
		return model.NewError(500, model.CodeInternal, "退出登录失败")
	}
	return nil
}
