// Package hash provides password hashing and verification using bcrypt.
package hash

import "golang.org/x/crypto/bcrypt"

// DefaultCost is the bcrypt work factor. 12 is a sensible production default.
const DefaultCost = 12

// Password hashes a plaintext password.
func Password(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Compare reports whether the plaintext matches the bcrypt hash.
func Compare(hashed, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}
