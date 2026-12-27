package access_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/access"
)

func TestCanChange(t *testing.T) {
	owner := uuid.New()
	for name, tc := range map[string]struct {
		user access.User
		want bool
	}{
		"the owner":     {access.User{ID: owner}, true},
		"somebody else": {access.User{ID: uuid.New()}, false},
		"an admin":      {access.User{ID: uuid.New(), Admin: true}, true},
	} {
		if got := tc.user.CanChange(owner); got != tc.want {
			t.Errorf("%s: CanChange() = %v, want %v", name, got, tc.want)
		}
	}
}
