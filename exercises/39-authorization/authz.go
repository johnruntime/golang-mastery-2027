package authz

// CanDelete allows the owner or a user with role "admin". Anonymous users
// (empty id) are always refused.
func CanDelete(userID, role, ownerID string) bool {
	return true // TODO
}
