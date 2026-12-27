// Package access decides who can change content.
package access

import "github.com/google/uuid"

// User is somebody who reads or changes content.
type User struct {
	ID uuid.UUID
	// Admin says whether the user can change the content of everybody.
	Admin bool
}

// CanChange reports whether the user can change what belongs to the owner.
func (u User) CanChange(owner uuid.UUID) bool { return u.Admin || u.ID == owner }
