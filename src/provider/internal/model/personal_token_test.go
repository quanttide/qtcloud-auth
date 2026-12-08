package model

import (
	"testing"
	"time"
)

func TestPersonalToken_Expired(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Minute)
	future := now.Add(time.Minute)

	cases := []struct {
		name string
		exp  *time.Time
		want bool
	}{
		{"无过期时间即不过期", nil, false},
		{"已过期", &past, true},
		{"未过期", &future, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := (PersonalToken{ExpiresAt: tc.exp}).Expired(now); got != tc.want {
				t.Fatalf("Expired = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPersonalToken_Revoked(t *testing.T) {
	now := time.Now()
	if (PersonalToken{}).Revoked() {
		t.Fatal("未撤销的令牌不该判为已撤销")
	}
	if !(PersonalToken{RevokedAt: &now}).Revoked() {
		t.Fatal("撤销时间非空应判为已撤销")
	}
}
