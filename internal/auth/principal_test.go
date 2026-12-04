package auth

import (
	"testing"

	"github.com/google/uuid"
)

// An admin's own limits narrow what they browse, but never what they manage.
func TestAdminViewLimitsDoNotLimitManagement(t *testing.T) {
	lib := uuid.New()
	p := Principal{
		UserID: uuid.New(), IsAdmin: true, Libraries: []uuid.UUID{lib}, BlockTags: []string{"adult"},
	}
	view := p.Scope()
	if view.AllLibraries || !view.Allows(lib) || view.Allows(uuid.New()) {
		t.Fatalf("admin view should be limited to their library, got %+v", view)
	}
	if len(view.BlockTags) != 1 {
		t.Fatalf("admin view should carry their tag rules, got %+v", view)
	}
	m := p.ManageScope()
	if !m.AllLibraries || len(m.AllowTags)+len(m.BlockTags) != 0 || m.UserID != p.UserID {
		t.Fatalf("management scope must see everything as the same user, got %+v", m)
	}
}
