package authorization

import "testing"

func TestRoleCapabilities(t *testing.T) {
	tests := []struct {
		role      string
		canWrite  bool
		canManage bool
	}{
		{"owner", true, true},
		{"admin", true, true},
		{"member", true, false},
		{"viewer", false, false},
		{"", false, false},
	}
	for _, test := range tests {
		if CanWrite(test.role) != test.canWrite || CanManage(test.role) != test.canManage {
			t.Fatalf("unexpected capabilities for %q", test.role)
		}
	}
}
