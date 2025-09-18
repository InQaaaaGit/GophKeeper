package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestPasswordHashing(t *testing.T) {
	password := "password123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	if !CheckPasswordHash(password, hash) {
		t.Error("password hash does not match original password")
	}

	if CheckPasswordHash("wrongpassword", hash) {
		t.Error("password check succeeded for wrong password")
	}
}

func TestJWT(t *testing.T) {
	userID := "user-id-123"
	secret := "test-secret"

	t.Run("Generate and Validate JWT", func(t *testing.T) {
		tokenString, err := GenerateJWT(userID, secret)
		if err != nil {
			t.Fatalf("failed to generate JWT: %v", err)
		}

		validatedUserID, err := ValidateJWT(tokenString, secret)
		if err != nil {
			t.Fatalf("failed to validate JWT: %v", err)
		}

		if validatedUserID != userID {
			t.Errorf("validated user ID does not match original. got %s, want %s", validatedUserID, userID)
		}
	})

	t.Run("Validate with wrong secret", func(t *testing.T) {
		tokenString, err := GenerateJWT(userID, secret)
		if err != nil {
			t.Fatalf("failed to generate JWT: %v", err)
		}

		_, err = ValidateJWT(tokenString, "wrong-secret")
		if err == nil {
			t.Error("expected JWT validation to fail with wrong secret")
		}
	})

	t.Run("Validate expired token", func(t *testing.T) {
		// Создаем просроченный токен
		expiredToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": userID,
			"exp": time.Now().Add(-time.Hour).Unix(),
		})
		tokenString, err := expiredToken.SignedString([]byte(secret))
		if err != nil {
			t.Fatalf("failed to sign expired token: %v", err)
		}

		_, err = ValidateJWT(tokenString, secret)
		if err == nil {
			t.Error("expected JWT validation to fail for expired token")
		}
	})
}
