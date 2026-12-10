package service

import "testing"

// TestPasswordOK: the password rule is at least 8 characters (and at most 72 bytes for bcrypt).
func TestPasswordOK(t *testing.T) {
	if passwordOK("1234567") {
		t.Error("7 characters: accepted, want refused")
	}
	if !passwordOK("12345678") {
		t.Error("8 characters: refused, want accepted")
	}
	if !passwordOK("ééééééé1") {
		t.Error("8 characters with accents: refused, want accepted")
	}
	if passwordOK(string(make([]byte, 73))) {
		t.Error("73 bytes: accepted, want refused")
	}
}

// TestPasswordHash: the right password matches its hash, a wrong one does not.
func TestPasswordHash(t *testing.T) {
	hash, err := hashPassword("panda-secret")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "panda-secret" {
		t.Fatal("the hash must not be the plain password")
	}
	if !passwordMatches(hash, "panda-secret") {
		t.Error("right password does not match")
	}
	if passwordMatches(hash, "panda-secreT") {
		t.Error("wrong password matches")
	}
}
