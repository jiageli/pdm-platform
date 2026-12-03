package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jiageli/pdm-platform/backend/internal/model"
)

type fakeDeny struct{ revoked map[string]bool }

func (f *fakeDeny) Revoke(context.Context, string, time.Duration) error { return nil }
func (f *fakeDeny) IsRevoked(_ context.Context, jti string) (bool, error) {
	return f.revoked[jti], nil
}

func TestJWTIssueParseAndPermissions(t *testing.T) {
	deny := &fakeDeny{revoked: map[string]bool{}}
	m := NewManager([]byte("test-only-secret-0123456789abcdef"), time.Hour, deny)
	user := model.User{ID: 7, Username: "u", DisplayName: "User", OrgID: 2}
	tok, exp, jti, err := m.Issue(user, []string{model.RoleViewer})
	if err != nil {
		t.Fatal(err)
	}
	if jti == "" || !exp.After(time.Now()) {
		t.Fatalf("bad token metadata: %q %v", jti, exp)
	}
	p, err := m.Parse(context.Background(), tok)
	if err != nil {
		t.Fatal(err)
	}
	if p.UserID != 7 || p.OrgID != 2 || !p.Has(PermEquipmentRead) {
		t.Fatalf("bad principal: %+v", p)
	}
	if p.Has(PermEquipmentWrite) {
		t.Fatal("viewer must not have write")
	}
	deny.revoked[jti] = true
	if _, err := m.Parse(context.Background(), tok); err == nil {
		t.Fatal("revoked token accepted")
	}
}

func TestJWTRejectsBadSignatureAndAlgorithm(t *testing.T) {
	m := NewManager([]byte("test-only-secret-0123456789abcdef"), time.Hour, nil)
	tok, _, _, err := m.Issue(model.User{ID: 1, OrgID: 1}, []string{model.RoleAdmin})
	if err != nil {
		t.Fatal(err)
	}
	other := NewManager([]byte("xxx3456789abcdef0123456789abcdef"), time.Hour, nil)
	if _, err := other.Parse(context.Background(), tok); err == nil {
		t.Fatal("token accepted with different secret")
	}
	if _, err := m.Parse(context.Background(), "not-a-token"); err == nil {
		t.Fatal("garbage token accepted")
	}
}

func TestRolePermissionMatrix(t *testing.T) {
	cases := []struct {
		role string
		perm string
		want bool
	}{
		{model.RoleAdmin, PermEquipmentWrite, true},
		{model.RoleDeviceManager, PermEquipmentWrite, true},
		{model.RoleDeviceManager, PermAuditRead, true},
		{model.RoleOperator, PermEquipmentWrite, false},
		{model.RoleOperator, PermEquipmentRead, true},
		{model.RoleMaintainer, PermSensorWrite, false},
		{model.RoleViewer, PermEquipmentRead, true},
		{model.RoleViewer, PermEquipmentRestore, false},
		{"UNKNOWN", PermEquipmentRead, false},
	}
	for _, c := range cases {
		perms := PermissionsFor([]string{c.role})
		got := false
		for _, p := range perms {
			if p == c.perm {
				got = true
			}
		}
		if got != c.want {
			t.Errorf("role %s perm %s got=%v want=%v", c.role, c.perm, got, c.want)
		}
	}
}

type denyError struct{}

func (denyError) Revoke(context.Context, string, time.Duration) error {
	return errors.New("redis down")
}
func (denyError) IsRevoked(context.Context, string) (bool, error) {
	return false, errors.New("redis down")
}

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("Passw0rd!123")
	if err != nil {
		t.Fatal(err)
	}
	if h == "Passw0rd!123" || !CheckPassword(h, "Passw0rd!123") || CheckPassword(h, "wrong") {
		t.Fatal("bcrypt check failed")
	}
}
