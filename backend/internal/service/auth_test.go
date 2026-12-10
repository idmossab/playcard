package service

import "testing"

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
