package web_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"

	"shipshape/internal/web"
)

func TestAWSFailuresLogMetadataWithoutMessagesOrResponseChanges(t *testing.T) {
	for _, dependency := range []struct{ service, operation, code string }{
		{"SES", "SendEmail", "MessageRejected"},
		{"DynamoDB", "PutItem", "AccessDeniedException"},
	} {
		for _, path := range []string{"/auth/otp", "/auth/session"} {
			t.Run(dependency.service+path, func(t *testing.T) {
				// Match the real SDK wrapper chain plus an adapter's fmt.Errorf.
				err := fmt.Errorf("adapter: %w", &smithy.OperationError{
					ServiceID: dependency.service, OperationName: dependency.operation,
					Err: &awshttp.ResponseError{
						RequestID: "aws-request-123",
						ResponseError: &smithyhttp.ResponseError{
							Response: &smithyhttp.Response{Response: &http.Response{StatusCode: 403}},
							Err: &smithy.GenericAPIError{Code: dependency.code,
								Message: "secret@example.com OTP 654321 Bearer token-secret https://secret-url"},
						},
					},
				})
				var buffer bytes.Buffer
				handler := web.NewHandler(dependencyFailure{err: err}, 30, slog.New(slog.NewJSONHandler(&buffer, nil)))
				body := `{"email":"dan@example.com"}`
				wantStatus := 202
				if path == "/auth/session" {
					body = `{"email":"dan@example.com","otp":"123456"}`
					wantStatus = 500
				}
				response := request(handler, "POST", path, body, "")
				status(t, response, wantStatus)
				records := decodeLogs(t, &buffer)
				if len(records) != 2 {
					t.Fatalf("expected error + completion logs, got %d", len(records))
				}
				for key, want := range map[string]any{
					"level": "ERROR", "aws_service": dependency.service,
					"aws_operation": dependency.operation, "aws_error_code": dependency.code,
					"aws_request_id": "aws-request-123", "request_id": response.Header().Get("X-Request-ID"),
				} {
					if records[0][key] != want {
						t.Errorf("%s = %v, want %v", key, records[0][key], want)
					}
				}
				if path == "/auth/otp" && response.Body.String() != "{\"message\":\"If the email is authorized, a verification code has been sent.\"}\n" {
					t.Fatal("generic OTP response changed")
				}
				for _, secret := range []string{"secret@example.com", "654321", "token-secret", "secret-url", "dan@example.com", "123456"} {
					if strings.Contains(buffer.String(), secret) || strings.Contains(response.Body.String(), secret) {
						t.Fatalf("secret leaked: %s", secret)
					}
				}
				for _, value := range []string{dependency.code, dependency.operation, "aws-request-123"} {
					if strings.Contains(response.Body.String(), value) {
						t.Fatal("AWS diagnostic metadata leaked into HTTP response")
					}
				}
			})
		}
	}
}
