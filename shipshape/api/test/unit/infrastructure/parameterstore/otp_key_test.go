package parameterstore_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"shipshape/internal/infrastructure/parameterstore"
)

func TestSecureOTPKey(t *testing.T) {
	for _, tc := range []struct {
		name, kind, value string
		status            int
		valid             bool
	}{
		{"valid", "SecureString", "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", 200, true},
		{"unencrypted", "String", "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", 200, false},
		{"wrong length", "SecureString", "0011", 200, false},
		{"invalid value", "SecureString", "not-a-key", 200, false},
		{"missing parameter", "SecureString", "", 400, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Name           string
					WithDecryption bool
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil || !request.WithDecryption || request.Name != "/test/otp-key" {
					t.Error("key must be explicitly decrypted from the selected parameter")
				}
				w.Header().Set("Content-Type", "application/x-amz-json-1.1")
				w.WriteHeader(tc.status)
				if tc.status != 200 {
					_, _ = w.Write([]byte(`{"__type":"ParameterNotFound","message":"missing"}`))
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"Parameter": map[string]string{"Type": tc.kind, "Value": tc.value}})
			}))
			defer server.Close()
			client := ssm.NewFromConfig(aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), HTTPClient: server.Client()}, func(o *ssm.Options) { o.BaseEndpoint = aws.String(server.URL) })
			key, err := parameterstore.LoadOTPKey(context.Background(), client, "/test/otp-key")
			if (err == nil) != tc.valid {
				t.Fatal("unexpected key-loading result")
			}
			if tc.valid && key[31] != 31 {
				t.Fatal("key bytes were decoded incorrectly")
			}
			if err != nil && tc.value != "" && strings.Contains(err.Error(), tc.value) {
				t.Fatal("key value leaked into an error")
			}
		})
	}
}
