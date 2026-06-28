package hash

import "testing"

func TestPasswordHashAndCompare(t *testing.T) {
	const plain = "Password123"

	hashed, err := Password(plain)
	if err != nil {
		t.Fatalf("Password() error = %v", err)
	}
	if hashed == plain {
		t.Fatal("hash must not equal plaintext")
	}
	if !Compare(hashed, plain) {
		t.Error("Compare() = false for correct password, want true")
	}
	if Compare(hashed, "wrong") {
		t.Error("Compare() = true for wrong password, want false")
	}
}

func TestPasswordHashesAreSalted(t *testing.T) {
	a, _ := Password("same")
	b, _ := Password("same")
	if a == b {
		t.Error("expected different hashes for the same input (salted)")
	}
}
