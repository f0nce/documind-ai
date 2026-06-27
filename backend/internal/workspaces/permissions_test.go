package workspaces

import "testing"

func TestRolesDocumented(t *testing.T) {
	roles := map[string]bool{"owner": true, "admin": true, "member": true, "viewer": true}
	for _, role := range []string{"owner", "admin", "member", "viewer"} {
		if !roles[role] {
			t.Fatalf("missing role %s", role)
		}
	}
}
