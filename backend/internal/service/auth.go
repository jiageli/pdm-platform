package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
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

func (s *Service) Login(ctx context.Context, req model.LoginRequest, ip string) (model.Session, *model.AppError) {
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		return model.Session{}, model.FieldError("username", "REQUIRED", "用户名和密码不能为空")
	}
	if len(req.Password) < 8 || len(req.Password) > 128 {
		return model.Session{}, model.FieldError("password", "LENGTH", "密码长度必须为 8-128")
	}
	if s.Store.Cache != nil && ip != "" {
		if n, err := s.Store.Cache.Incr(ctx, "pdm:login:"+ip, time.Minute); err == nil && int(n) > s.Cfg.LoginRateLimit {
			return model.Session{}, &model.AppError{Status: 429, Code: model.CodeTooManyRequests, Message: "登录尝试过于频繁，请稍后再试"}
		}
	}
	var user model.User
	err := s.Store.DB.WithContext(ctx).Where("username = ?", req.Username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	if err != nil {
		return model.Session{}, model.NewError(500, model.CodeInternal, "登录失败")
	}
	if user.Status != "" && user.Status != "ACTIVE" {
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		return model.Session{}, model.NewError(401, model.CodeInvalidCredentials, "用户名或密码错误")
	}
	roles, err := s.rolesForUser(ctx, user.ID)
	if err != nil {
		return model.Session{}, model.NewError(500, model.CodeInternal, "读取用户角色失败")
	}
	token, exp, _, err := s.Auth.Issue(user, roles)
	if err != nil {
		return model.Session{}, model.NewError(500, model.CodeInternal, "签发令牌失败")
	}
	perms := auth.PermissionsFor(roles)
	return model.Session{
		Token: token, ExpiresAt: exp.UTC().Format(time.RFC3339),
		User: s.userOut(ctx, user, roles), Permissions: perms, Menus: auth.MenuFor(perms),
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
	return model.MeResponse{User: s.userOut(ctx, user, roles), Permissions: perms, Menus: auth.MenuFor(perms)}, nil
}

func (s *Service) Logout(ctx context.Context, p *auth.Principal) *model.AppError {
	if err := s.Auth.Revoke(ctx, p); err != nil {
		return model.NewError(500, model.CodeInternal, "退出登录失败")
	}
	return nil
}

func (s *Service) SSOAuthorize(ctx context.Context, redirect string) model.SsoAuthorizeResponse {
	state := make([]byte, 8)
	_, _ = rand.Read(state)
	base := "https://mock-sso.local/authorize"
	u, err := url.Parse(base)
	if err == nil {
		q := u.Query()
		q.Set("mode", "mock")
		if redirect != "" {
			q.Set("redirect", redirect)
		}
		q.Set("state", hex.EncodeToString(state))
		u.RawQuery = q.Encode()
		base = u.String()
	}
	return model.SsoAuthorizeResponse{Mode: "mock", AuthorizeURL: base, State: hex.EncodeToString(state)}
}
