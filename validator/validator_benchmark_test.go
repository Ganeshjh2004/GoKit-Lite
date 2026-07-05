package validator_test

import (
	"testing"

	"github.com/sgdevelopers29-afk/GoKit-Lite/validator"
)

type BenchmarkStruct struct {
	Name            string `required:"true" minLength:"2" maxLength:"50"`
	Email           string `required:"true" email:"true"`
	Age             int    `min:"18" max:"120"`
	Password        string `required:"true" minLength:"8"`
	ConfirmPassword string `required:"true" eqField:"Password"`
	Role            string `oneOf:"admin,user,guest"`
}

var validData = BenchmarkStruct{
	Name:            "Jane Doe",
	Email:           "jane.doe@example.com",
	Age:             30,
	Password:        "securepassword",
	ConfirmPassword: "securepassword",
	Role:            "admin",
}

func BenchmarkValidate(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = validator.Validate(validData)
	}
}

func BenchmarkValidateAll(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = validator.ValidateAll(validData)
	}
}
