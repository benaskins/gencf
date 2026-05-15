package discover

import "testing"

func TestLogicalIDFromIdentifier(t *testing.T) {
	tests := []struct{ in, want string }{
		{"my-sql-instance", "MySqlInstance"},
		{"prod-db-01", "ProdDb01"},
		{"already-camel", "AlreadyCamel"},
		{"", "Resource"},
	}
	for _, tc := range tests {
		got := logicalIDFromIdentifier(tc.in)
		if got != tc.want {
			t.Errorf("logicalIDFromIdentifier(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
