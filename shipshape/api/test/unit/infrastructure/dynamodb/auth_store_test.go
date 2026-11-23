package dynamodb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"shipshape/internal/core/model"
	"shipshape/internal/infrastructure/dynamodb"
)

func TestOTPConflictRereadsAndReapplies(t *testing.T) {
	var gets, puts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		switch {
		case strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".GetItem"):
			var input struct{ ConsistentRead bool }
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil || !input.ConsistentRead {
				t.Error("OTP read must be strongly consistent")
			}
			version := gets.Add(1)
			_, _ = fmt.Fprintf(w, `{"Item":{"pk":{"S":"OTP#dan@example.com"},"version":{"N":"%d"},"attempts":{"N":"%d"}}}`, version, version-1)
		case strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".PutItem"):
			var input struct {
				ConditionExpression       string
				ExpressionAttributeValues map[string]struct{ N string }
			}
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Error("invalid write request")
			}
			number := puts.Add(1)
			if input.ConditionExpression != "#version = :version" || input.ExpressionAttributeValues[":version"].N != fmt.Sprint(number) {
				t.Error("write did not check freshly read version")
			}
			if number == 1 {
				w.WriteHeader(400)
				_, _ = w.Write([]byte(`{"__type":"com.amazonaws.dynamodb.v20120810#ConditionalCheckFailedException","message":"conflict"}`))
			} else {
				_, _ = w.Write([]byte(`{}`))
			}
		default:
			t.Error("unexpected DynamoDB action")
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	client := awsdynamodb.NewFromConfig(aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), HTTPClient: server.Client()}, func(o *awsdynamodb.Options) { o.BaseEndpoint = aws.String(server.URL) })
	store := dynamodb.NewAuthStore(client, "test-auth")
	calls, finalAttempts := 0, 0
	if err := store.UpdateOTP(context.Background(), "dan@example.com", func(state *model.OTPState) {
		calls++
		state.Attempts++
		finalAttempts = state.Attempts
	}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || finalAttempts != 2 || gets.Load() != 2 || puts.Load() != 2 {
		t.Fatal("conflict did not reapply against fresh state")
	}
}
