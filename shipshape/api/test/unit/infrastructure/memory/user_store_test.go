package memory_test

import (
	"context"
	"testing"

	"shipshape/internal/infrastructure/memory"
)

func TestUserStoreLookup(t *testing.T) {
	users := memory.NewUserStore("  Friend@Example.COM ", "other@example.com")
	for _, tc := range []struct {
		email string
		found bool
	}{
		{"friend@example.com", true}, // constructor input is normalized
		{"other@example.com", true},
		{"stranger@example.com", false},
		{"", false},
	} {
		user, err := users.FindUser(context.Background(), tc.email)
		if err != nil || (user != nil) != tc.found || (tc.found && user.Email != tc.email) {
			t.Fatalf("FindUser(%q) = %v, %v", tc.email, user, err)
		}
	}
	if user, _ := memory.NewUserStore().FindUser(context.Background(), "friend@example.com"); user != nil {
		t.Fatal("an empty store must contain no users")
	}
}

func TestUserStoreHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := memory.NewUserStore("a@example.com").FindUser(ctx, "a@example.com"); err == nil {
		t.Fatal("a cancelled context must surface as an error, not as 'not found'")
	}
}
