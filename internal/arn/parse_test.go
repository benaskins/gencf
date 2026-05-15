package arn

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		name           string
		in             string
		wantService    string
		wantRegion     string
		wantAccount    string
		wantResType    string
		wantResID      string
	}{
		{
			name:        "rds db instance",
			in:          "arn:aws:rds:ap-southeast-2:123456789012:db:my-sql-instance",
			wantService: "rds",
			wantRegion:  "ap-southeast-2",
			wantAccount: "123456789012",
			wantResType: "db",
			wantResID:   "my-sql-instance",
		},
		{
			name:        "iam role with slash",
			in:          "arn:aws:iam::123456789012:role/MyRole",
			wantService: "iam",
			wantRegion:  "",
			wantAccount: "123456789012",
			wantResType: "role",
			wantResID:   "MyRole",
		},
		{
			name:        "s3 bucket flat",
			in:          "arn:aws:s3:::my-bucket",
			wantService: "s3",
			wantRegion:  "",
			wantAccount: "",
			wantResType: "",
			wantResID:   "my-bucket",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.in)
			if err != nil {
				t.Fatalf("Parse(%q) err: %v", tc.in, err)
			}
			if got.Service != tc.wantService {
				t.Errorf("Service = %q, want %q", got.Service, tc.wantService)
			}
			if got.Region != tc.wantRegion {
				t.Errorf("Region = %q, want %q", got.Region, tc.wantRegion)
			}
			if got.AccountID != tc.wantAccount {
				t.Errorf("AccountID = %q, want %q", got.AccountID, tc.wantAccount)
			}
			if got.ResourceType != tc.wantResType {
				t.Errorf("ResourceType = %q, want %q", got.ResourceType, tc.wantResType)
			}
			if got.ResourceID != tc.wantResID {
				t.Errorf("ResourceID = %q, want %q", got.ResourceID, tc.wantResID)
			}
		})
	}
}

func TestParse_Invalid(t *testing.T) {
	if _, err := Parse("not-an-arn"); err == nil {
		t.Errorf("expected error for invalid ARN")
	}
}
