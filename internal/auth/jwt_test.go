package auth

import (
	"testing"
	"time"
)

func TestIssueParseUserToken(t *testing.T) {
	secret := []byte("test-secret-key-32bytes-long!!")
	tok, exp, err := IssueUserToken(secret, 42, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if tok == "" || !exp.After(time.Now().UTC()) {
		t.Fatalf("bad token/exp")
	}
	id, err := ParseUserToken(secret, tok)
	if err != nil || id != 42 {
		t.Fatalf("parse: id=%d err=%v", id, err)
	}
	_, err = ParseUserToken(secret, tok+"x")
	if err == nil {
		t.Fatal("expected error for tampered token")
	}
}
