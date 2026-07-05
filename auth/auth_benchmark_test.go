package auth_test

import (
	"testing"

	"github.com/sgdevelopers29-afk/GoKit-Lite/auth"
)

func BenchmarkGenerateToken(b *testing.B) {
	auth.SetSecret("super-secret-key-for-benchmarking")
	claims := auth.Claims{
		UserID: "user_12345",
		Email:  "test@example.com",
		Role:   "admin",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := auth.GenerateToken(claims)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateToken(b *testing.B) {
	auth.SetSecret("super-secret-key-for-benchmarking")
	claims := auth.Claims{
		UserID: "user_12345",
		Email:  "test@example.com",
		Role:   "admin",
	}
	token, _ := auth.GenerateToken(claims)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := auth.ValidateToken(token)
		if err != nil {
			b.Fatal(err)
		}
	}
}
