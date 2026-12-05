package admin

import (
	"context"
	"github.com/courverse/courverse-api/internal/identity"
	"testing"
)

func TestPageBounds(t *testing.T) {
	cases := []struct{ page, limit, wantPage, wantLimit int }{
		{0, 0, 1, 25}, {-1, -10, 1, 25}, {3, 50, 3, 50}, {2, 500, 2, 100},
	}
	for _, tc := range cases {
		page, limit := pageBounds(tc.page, tc.limit)
		if page != tc.wantPage || limit != tc.wantLimit {
			t.Fatalf("pageBounds(%d,%d) = (%d,%d), want (%d,%d)", tc.page, tc.limit, page, limit, tc.wantPage, tc.wantLimit)
		}
	}
}

func TestAdminMutationInputGuardsRunBeforeDatabase(t *testing.T) {
	repo := identity.NewRepository(nil)
	if err := repo.UpdateUserStatus(context.Background(), "actor", "target", "UNKNOWN", "reason"); err != identity.ErrInvalid {
		t.Fatalf("invalid status should return ErrInvalid before database access, got %v", err)
	}
	if err := repo.UpdateUserStatus(context.Background(), "same", "same", "ACTIVE", "reason"); err != identity.ErrForbidden {
		t.Fatalf("self status change should return ErrForbidden, got %v", err)
	}
	if err := repo.ReplaceUserRoles(context.Background(), "actor", "target", []string{"ADMIN"}, " "); err != identity.ErrInvalid {
		t.Fatalf("empty role-change reason should return ErrInvalid, got %v", err)
	}
	if err := repo.ReplaceUserRoles(context.Background(), "actor", "target", nil, "reason"); err != identity.ErrInvalid {
		t.Fatalf("empty role list should return ErrInvalid, got %v", err)
	}
}
