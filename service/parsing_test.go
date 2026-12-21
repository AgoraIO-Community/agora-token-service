package service

import "testing"

func TestParseExpiryBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		expiry  string
		want    uint32
		wantErr bool
	}{
		{name: "zero", expiry: "0", want: 0},
		{name: "default", expiry: "3600", want: 3600},
		{name: "max uint32", expiry: "4294967295", want: 4294967295},
		{name: "just above max uint32", expiry: "4294967296", wantErr: true},
		{name: "just above max uint32 plus one", expiry: "4294967297", wantErr: true},
		{name: "far above max uint32", expiry: "99999999999", wantErr: true},
		{name: "not a number", expiry: "abc", wantErr: true},
		{name: "negative", expiry: "-1", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseExpiry(test.expiry)
			if test.wantErr {
				if err == nil {
					t.Fatalf("parseExpiry(%q) = %d, want an error", test.expiry, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseExpiry(%q) returned error: %v", test.expiry, err)
			}
			if got != test.want {
				t.Fatalf("parseExpiry(%q) = %d, want %d", test.expiry, got, test.want)
			}
		})
	}
}
