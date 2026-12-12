package store

import (
	"context"
	"testing"
	"time"

	"github.com/hrodrig/groot-share/internal/auth"
)

func TestGuardLastAdmin(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	root, err := st.CreateUser(ctx, "root", "root", hash, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.GuardLastAdmin(ctx, root.ID, auth.RoleAdmin, false); err != ErrLastAdmin {
		t.Fatalf("want last admin, got %v", err)
	}
	if err := st.GuardLastAdmin(ctx, root.ID, auth.RoleUploader, true); err != ErrLastAdmin {
		t.Fatalf("demote last admin: %v", err)
	}
	other, err := st.CreateUser(ctx, "backup", "backup", hash, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.GuardLastAdmin(ctx, root.ID, auth.RoleUploader, true); err != nil {
		t.Fatalf("two admins demote one: %v", err)
	}
	if err := st.UpdateUser(ctx, root.ID, auth.RoleUploader, true); err != nil {
		t.Fatal(err)
	}
	if err := st.GuardLastAdmin(ctx, other.ID, auth.RoleUploader, false); err != ErrLastAdmin {
		t.Fatalf("last remaining admin: %v", err)
	}
}

func TestListUsers(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateUser(ctx, "zebra", "zebra", hash, auth.RoleViewer); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateUser(ctx, "alpha", "alpha", hash, auth.RoleUploader); err != nil {
		t.Fatal(err)
	}
	items, err := st.ListUsers(ctx)
	if err != nil || len(items) != 2 {
		t.Fatalf("list len=%d err=%v", len(items), err)
	}
	if items[0].Username != "alpha" || items[1].Username != "zebra" {
		t.Fatalf("order %q %q", items[0].Username, items[1].Username)
	}
}

func TestRemoveUser(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	root, err := st.CreateUser(ctx, "root", "root", hash, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.RemoveUser(ctx, root.ID); err != ErrLastAdmin {
		t.Fatalf("last admin remove: %v", err)
	}
	bob, err := st.CreateUser(ctx, "bob", "bob", hash, auth.RoleUploader)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.RemoveUser(ctx, bob.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UserByID(ctx, bob.ID); err != ErrNotFound {
		t.Fatalf("bob still there: %v", err)
	}
}

func TestRemoveUserWithPinsAndShares(t *testing.T) {
	// #88: share_links.created_by has no ON DELETE CASCADE; RemoveUser must
	// delete those rows in-tx so hard-delete succeeds. Pins cascade via FK.
	st := archiveStore(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	alice, err := st.CreateUser(ctx, "alice", "Alice", hash, auth.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	aid := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if err := st.InsertArchiveMeta(ctx, Archive{ID: aid, Key: "a.tar.gz", Size: 1, SHA256: "deadbeef"}); err != nil {
		t.Fatal(err)
	}
	if err := st.AddPin(ctx, alice.ID, Archive{ID: aid, Key: "a.tar.gz", Size: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateShareLink(ctx, aid, "tokhash-alice", alice.ID, "lab", 0, time.Now().UTC().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateUser(ctx, alice.ID, auth.RoleAdmin, false); err != nil {
		t.Fatal(err)
	}
	if err := st.RemoveUser(ctx, alice.ID); err != nil {
		t.Fatalf("RemoveUser with pin+share: %v", err)
	}
	if _, err := st.UserByID(ctx, alice.ID); err != ErrNotFound {
		t.Fatalf("alice still present: %v", err)
	}
	var pins, shares int
	if err := st.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM archive_pins WHERE user_id = ?`, alice.ID).Scan(&pins); err != nil {
		t.Fatal(err)
	}
	if err := st.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM share_links WHERE created_by = ?`, alice.ID).Scan(&shares); err != nil {
		t.Fatal(err)
	}
	if pins != 0 || shares != 0 {
		t.Fatalf("want 0 orphans, got pins=%d shares=%d", pins, shares)
	}
}
