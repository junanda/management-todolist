package jwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestGenerateAndParse(t *testing.T) {
	m := NewManager("test-secret")
	userID := uuid.New()

	tok, err := m.Generate(userID, AccessToken, time.Minute)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	claims, err := m.Parse(tok.Token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.Subject != userID.String() {
		t.Errorf("Subject = %q, want %q", claims.Subject, userID.String())
	}
	if claims.Type != AccessToken {
		t.Errorf("Type = %q, want %q", claims.Type, AccessToken)
	}
	if claims.ID != tok.JTI {
		t.Errorf("jti = %q, want %q", claims.ID, tok.JTI)
	}
}

func TestParseExpiredToken(t *testing.T) {
	m := NewManager("test-secret")
	tok, _ := m.Generate(uuid.New(), AccessToken, -time.Minute) // already expired

	if _, err := m.Parse(tok.Token); err != ErrExpiredToken {
		t.Errorf("Parse() error = %v, want ErrExpiredToken", err)
	}
}

func TestParseWrongSecret(t *testing.T) {
	signer := NewManager("secret-a")
	verifier := NewManager("secret-b")
	tok, _ := signer.Generate(uuid.New(), AccessToken, time.Minute)

	if _, err := verifier.Parse(tok.Token); err != ErrInvalidToken {
		t.Errorf("Parse() error = %v, want ErrInvalidToken", err)
	}
}

func TestParseGarbage(t *testing.T) {
	m := NewManager("test-secret")
	if _, err := m.Parse("not-a-jwt"); err != ErrInvalidToken {
		t.Errorf("Parse() error = %v, want ErrInvalidToken", err)
	}
}
