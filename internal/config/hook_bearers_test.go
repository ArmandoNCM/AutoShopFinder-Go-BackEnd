package config

import "testing"

func TestParseHookDriverBearers(t *testing.T) {
	m, err := parseHookDriverBearers("abc:1, def:2 ")
	if err != nil {
		t.Fatal(err)
	}
	if m["abc"] != 1 || m["def"] != 2 {
		t.Fatalf("got %#v", m)
	}
	if _, err := parseHookDriverBearers("bad"); err == nil {
		t.Fatal("expected error")
	}
}
