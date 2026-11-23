package dynamodb_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"shipshape/internal/infrastructure/dynamodb"
)

func TestUserStoreReadsTheUserItemConsistently(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		response string
		found    bool
		fails    bool
	}{
		{"item present, extra attributes ignored", 200, `{"Item":{"pk":{"S":"USER#friend@example.com"},"note":{"S":"added in console"}}}`, true, false},
		{"item absent", 200, `{}`, false, false},
		{"dependency error", 500, `{"__type":"com.amazonaws.dynamodb.v20120810#InternalServerError","message":"private-detail"}`, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var seen struct {
				TableName      string
				Key            map[string]map[string]string
				ConsistentRead bool
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".GetItem") {
					t.Error("a user lookup must be a single GetItem")
				}
				_ = json.NewDecoder(r.Body).Decode(&seen)
				w.Header().Set("Content-Type", "application/x-amz-json-1.0")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.response))
			}))
			defer server.Close()
			client := awsdynamodb.NewFromConfig(aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), HTTPClient: server.Client(), RetryMaxAttempts: 1},
				func(o *awsdynamodb.Options) { o.BaseEndpoint = aws.String(server.URL) })

			user, err := dynamodb.NewUserStore(client, "test-auth").FindUser(context.Background(), "friend@example.com")
			if (err != nil) != tc.fails || (user != nil) != tc.found {
				t.Fatalf("user=%v err=%v", user, err)
			}
			if seen.TableName != "test-auth" || seen.Key["pk"]["S"] != "USER#friend@example.com" {
				t.Fatalf("read the wrong item: table=%q key=%v", seen.TableName, seen.Key)
			}
			if !seen.ConsistentRead {
				t.Fatal("removing a user must take effect immediately, so the read must be strongly consistent")
			}
			if tc.found && user.Email != "friend@example.com" {
				t.Fatal("wrong user returned")
			}
		})
	}
}
