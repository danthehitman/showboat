package utils_test

import (
	"net/http/httptest"
	"testing"

	"shipshape/internal/web/utils"
)

func TestBearerToken(t *testing.T) {
	for _, tc := range []struct {
		name    string
		headers []string
		want    string
	}{
		{"missing", nil, ""},
		{"valid", []string{"Bearer abc-DEF_123"}, "abc-DEF_123"},
		{"case insensitive scheme", []string{"bEaReR abc"}, "abc"},
		{"padding", []string{"Bearer abc=="}, "abc=="},
		{"missing credential", []string{"Bearer"}, ""},
		{"wrong scheme", []string{"Basic abc"}, ""},
		{"extra fields", []string{"Bearer abc def"}, ""},
		{"combined headers", []string{"Bearer abc, Bearer def"}, ""},
		{"duplicate headers", []string{"Bearer abc", "Bearer def"}, ""},
		{"padding inside token", []string{"Bearer ab=c"}, ""},
		{"padding only", []string{"Bearer ==="}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			for _, value := range tc.headers {
				r.Header.Add("Authorization", value)
			}
			if got := utils.BearerToken(r); got != tc.want {
				t.Fatal("unexpected parsed credential")
			}
		})
	}
}
