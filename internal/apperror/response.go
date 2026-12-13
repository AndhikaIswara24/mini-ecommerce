package apperror

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
)

// FieldError menjelaskan masalah validasi pada satu field request.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ParseValidation mengubah error validator Gin menjadi respons API yang konsisten.
func ParseValidation(err error) []FieldError {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return []FieldError{{Field: "body", Message: "Format JSON tidak valid"}}
	}
	out := make([]FieldError, 0, len(ve))
	for _, fe := range ve {
		out = append(out, FieldError{Field: fe.Field(), Message: messageFor(fe)})
	}
	return out
}

// messageFor memetakan aturan validasi menjadi pesan error berbahasa Indonesia.
func messageFor(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Field ini wajib diisi"
	case "min":
		return fmt.Sprintf("minimal %s karakter", fe.Param())
	case "max":
		return fmt.Sprintf("maksimal %s karakter", fe.Param())
	case "gt":
		return fmt.Sprintf("harus lebih besar dari %s", fe.Param())
	case "gte":
		return fmt.Sprintf("harus lebih besar dari atau sama dengan %s", fe.Param())
	case "len":
		return fmt.Sprintf("harus %s karakter", fe.Param())
	case "alphanum":
		return "hanya boleh mengandung huruf dan angka"
	}
	return "Field ini tidak valid"
}
