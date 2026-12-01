// SPDX-License-Identifier: MIT

package xmage

import (
	"errors"
	"testing"
)

func TestConfigDefaults(t *testing.T) {
	c := Config{Server: "xmage.de:17171"}
	if err := c.defaults(); err != nil || len(c.Servers) != 1 || c.Servers[0].ID != "x" || c.Servers[0].Accounts != "optional" || c.Servers[0].User != "tablenet" {
		t.Fatal("只给一台的简写要拼成一台", c.Servers, err)
	}
	bad := []Config{
		{Servers: []ServerConfig{{ID: "DE", Address: "a:1"}}},
		{Servers: []ServerConfig{{ID: "de", Address: "a:1"}, {ID: "de", Address: "b:1"}}},
		{Servers: []ServerConfig{{ID: "de", Address: "nohost"}}},
		{Servers: []ServerConfig{{ID: "us", Address: "a:1", Accounts: "required"}}},
	}
	for i, b := range bad {
		if err := b.defaults(); err == nil {
			t.Fatalf("第 %d 份配置应当报错", i)
		}
	}
}

func TestQueueServerAndAuthError(t *testing.T) {
	a := &Adapter{servers: []*server{{cfg: ServerConfig{ID: "a"}}, {cfg: ServerConfig{ID: "b", Queue: true}}}}
	if a.queueServer().cfg.ID != "b" {
		t.Fatal("排队开桌要在设了 queue 的那台")
	}
	if !isAuthError(errors.New("Wrong username or password")) || isAuthError(errors.New("Server is likely offline")) {
		t.Fatal("认不准「要注册」")
	}
}

func TestGuestNameFitsServerLimit(t *testing.T) {
	for _, limit := range []int{0, 3, 4, 6, 10, 14, 20} {
		for _, display := range []string{"", "G-Frenzy", "一个很长的中文名字", "averyveryverylongname"} {
			u := xmageUser(display, limit)
			want := limit
			if want <= 0 || want > defaultNameMax {
				want = defaultNameMax
			}
			if len(u) < 3 || len(u) > want {
				t.Fatalf("limit %d display %q → %q (len %d)", limit, display, u, len(u))
			}
			for _, r := range u {
				if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_') {
					t.Fatalf("bad char in %q", u)
				}
			}
		}
	}
	if n, ok := nameLimitFrom(errors.New("连不上 XMage：User name may not be longer than 10 characters")); !ok || n != 10 {
		t.Fatalf("nameLimitFrom = %d %v", n, ok)
	}
	tries := []string{}
	user, limit, err := connectGuest("G-Frenzy", 0, func(u string) error {
		tries = append(tries, u)
		if len(u) > 10 {
			return errors.New("User name may not be longer than 10 characters")
		}
		return nil
	})
	if err != nil || limit != 10 || len(user) > 10 || len(tries) > 2 {
		t.Fatalf("connectGuest = %q %d %v tries %v", user, limit, err, tries)
	}
}
