//go:build functional

package functional_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type emailMessage struct {
	ID          string `json:"Id"`
	Destination struct {
		To []string `json:"ToAddresses"`
	} `json:"Destination"`
	Body struct {
		Text string `json:"text_part"`
	} `json:"Body"`
}

type sessionResponse struct {
	Token     string    `json:"token"`
	TokenType string    `json:"token_type"`
	ExpiresAt time.Time `json:"expires_at"`
}

func localAWSEndpoint(t *testing.T) string {
	t.Helper()
	endpoint := os.Getenv("SHIPSHAPE_FT_AWS_URL")
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "http" || parsed.Port() != "4566" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path != "" || (parsed.Hostname() != "localstack" && parsed.Hostname() != "localhost" && parsed.Hostname() != "127.0.0.1") {
		t.Fatal("SHIPSHAPE_FT_AWS_URL must explicitly target the local emulator on HTTP port 4566")
	}
	return endpoint
}

func messages(t *testing.T, email string) []emailMessage {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(localAWSEndpoint(t) + "/_aws/ses")
	if err != nil {
		t.Fatal("cannot inspect local SES messages")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("local SES inspection failed")
	}
	var result struct {
		Messages []emailMessage `json:"messages"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1024*1024)).Decode(&result); err != nil {
		t.Fatal("invalid SES inspection response")
	}
	filtered := []emailMessage{}
	for _, message := range result.Messages {
		for _, recipient := range message.Destination.To {
			if recipient == email {
				filtered = append(filtered, message)
				break
			}
		}
	}
	return filtered
}

func (a *apiClient) issueOTP(t *testing.T, email string) string {
	t.Helper()
	seen := map[string]bool{}
	for _, message := range messages(t, email) {
		seen[message.ID] = true
	}
	body, _ := json.Marshal(map[string]string{"email": email})
	a.call(t, "POST", "/auth/otp", string(body), map[string]string{"Content-Type": "application/json"}, 202)
	deadline := time.Now().Add(5 * time.Second)
	pattern := regexp.MustCompile(`verification code is ([0-9]{6})`)
	for time.Now().Before(deadline) {
		for _, message := range messages(t, email) {
			if seen[message.ID] {
				continue
			}
			matches := pattern.FindStringSubmatch(message.Body.Text)
			if len(matches) == 2 {
				return matches[1]
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("no new verification email received from local SES")
	return ""
}

func (a *apiClient) signIn(t *testing.T, email, code string) sessionResponse {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "otp": code})
	data, _ := a.call(t, "POST", "/auth/session", string(body), map[string]string{"Content-Type": "application/json"}, 201)
	var session sessionResponse
	if err := json.Unmarshal(data, &session); err != nil {
		t.Fatal("invalid session JSON")
	}
	if len(session.Token) != 43 || session.TokenType != "Bearer" || !session.ExpiresAt.After(time.Now()) {
		t.Fatal("invalid session credential metadata")
	}
	return session
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}
func sessionBody(email, code string) string {
	body, _ := json.Marshal(map[string]string{"email": email, "otp": code})
	return string(body)
}

func TestSESAuthenticationLifecycle(t *testing.T) {
	a := newClient(t)
	email := "lifecycle@example.com"
	code := a.issueOTP(t, email)
	otp := readRecord(t, "OTP#"+email)
	digest, ok := otp["digest"].(*types.AttributeValueMemberB)
	if !ok || len(digest.Value) != 32 {
		t.Fatal("OTP was not stored as a digest")
	}
	session := a.signIn(t, email, code)
	data, _ := a.call(t, "GET", "/api/me", "", bearer(session.Token), 200)
	var identity struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(data, &identity); err != nil || identity.Email != email {
		t.Fatal("wrong authenticated identity")
	}
	tokenDigest := sha256.Sum256([]byte(session.Token))
	stored := readRecord(t, "TOKEN#"+hex.EncodeToString(tokenDigest[:]))
	storedDigest, ok := stored["digest"].(*types.AttributeValueMemberB)
	if !ok || string(storedDigest.Value) != string(tokenDigest[:]) {
		t.Fatal("session digest was not persisted correctly")
	}
	for _, value := range stored {
		if text, ok := value.(*types.AttributeValueMemberS); ok && text.Value == session.Token {
			t.Fatal("raw session token persisted")
		}
	}
	a.call(t, "POST", "/auth/session", sessionBody(email, code), map[string]string{"Content-Type": "application/json"}, 401)
	a.call(t, "DELETE", "/auth/session", "", bearer(session.Token), 204)
	a.call(t, "GET", "/api/me", "", bearer(session.Token), 401)
}

func TestSessionReplacement(t *testing.T) {
	a := newClient(t)
	email := "replacement@example.com"
	first := a.signIn(t, email, a.issueOTP(t, email))
	second := a.signIn(t, email, a.issueOTP(t, email))
	a.call(t, "GET", "/api/me", "", bearer(first.Token), 401)
	a.call(t, "DELETE", "/auth/session", "", bearer(first.Token), 401)
	a.call(t, "GET", "/api/me", "", bearer(second.Token), 200)
	a.call(t, "DELETE", "/auth/session", "", bearer(second.Token), 204)
}

func TestDynamoDBOTPAttemptLimit(t *testing.T) {
	a := newClient(t)
	email := "attempts@example.com"
	code := a.issueOTP(t, email)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for range 5 {
		a.call(t, "POST", "/auth/session", sessionBody(email, wrong), map[string]string{"Content-Type": "application/json"}, 401)
	}
	a.call(t, "POST", "/auth/session", sessionBody(email, code), map[string]string{"Content-Type": "application/json"}, 401)
}

func TestDynamoDBOTPRequestLimit(t *testing.T) {
	a := newClient(t)
	email := "requests@example.com"
	var code string
	for range 3 {
		code = a.issueOTP(t, email)
	}
	before := len(messages(t, email))
	a.call(t, "POST", "/auth/otp", fmt.Sprintf(`{"email":%q}`, email), map[string]string{"Content-Type": "application/json"}, 202)
	if len(messages(t, email)) != before {
		t.Fatal("rate-limited OTP request sent email")
	}
	// A limited request must not replace the last valid code.
	session := a.signIn(t, email, code)
	a.call(t, "DELETE", "/auth/session", "", bearer(session.Token), 204)
}

func TestConcurrentDynamoDBOTPConsumption(t *testing.T) {
	a := newClient(t)
	email := "concurrent@example.com"
	code := a.issueOTP(t, email)
	type outcome struct {
		status int
		token  string
		err    bool
	}
	outcomes := make(chan outcome, 12)
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			req, err := http.NewRequest("POST", a.baseURL+"/auth/session", strings.NewReader(sessionBody(email, code)))
			if err != nil {
				outcomes <- outcome{err: true}
				return
			}
			req.Header.Set("Content-Type", "application/json")
			res, err := a.http.Do(req)
			if err != nil {
				outcomes <- outcome{err: true}
				return
			}
			defer res.Body.Close()
			var session sessionResponse
			if res.StatusCode == 201 {
				if err := json.NewDecoder(res.Body).Decode(&session); err != nil {
					outcomes <- outcome{err: true}
					return
				}
			}
			outcomes <- outcome{status: res.StatusCode, token: session.Token}
		})
	}
	wg.Wait()
	close(outcomes)
	successes := 0
	token := ""
	for result := range outcomes {
		if result.err {
			t.Fatal("concurrent HTTP request failed")
		}
		switch result.status {
		case 201:
			successes++
			token = result.token
		case 401:
		default:
			t.Fatalf("unexpected concurrent verification status %d", result.status)
		}
	}
	if successes != 1 {
		t.Fatalf("one OTP issued %d sessions", successes)
	}
	a.call(t, "GET", "/api/me", "", bearer(token), 200)
	a.call(t, "DELETE", "/auth/session", "", bearer(token), 204)
}

func localDynamoClient(t *testing.T) *dynamodb.Client {
	t.Helper()
	return dynamodb.NewFromConfig(aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), HTTPClient: &http.Client{Timeout: 5 * time.Second}}, func(o *dynamodb.Options) { o.BaseEndpoint = aws.String(localAWSEndpoint(t)) })
}

func readRecord(t *testing.T, pk string) map[string]types.AttributeValue {
	t.Helper()
	client := localDynamoClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := client.GetItem(ctx, &dynamodb.GetItemInput{TableName: aws.String("shipshape-ft-auth"), Key: map[string]types.AttributeValue{"pk": &types.AttributeValueMemberS{Value: pk}}, ConsistentRead: aws.Bool(true)})
	if err != nil || len(out.Item) == 0 {
		t.Fatal("persisted auth record not found")
	}
	return out.Item
}

func TestConcurrentDynamoDBOTPRequestLimit(t *testing.T) {
	a := newClient(t)
	email := "issuance@example.com"
	var wg sync.WaitGroup
	statuses := make(chan int, 12)
	for range 12 {
		wg.Go(func() {
			req, err := http.NewRequest("POST", a.baseURL+"/auth/otp", strings.NewReader(fmt.Sprintf(`{"email":%q}`, email)))
			if err != nil {
				statuses <- 0
				return
			}
			req.Header.Set("Content-Type", "application/json")
			res, err := a.http.Do(req)
			if err != nil {
				statuses <- 0
				return
			}
			defer res.Body.Close()
			_, _ = io.Copy(io.Discard, res.Body)
			statuses <- res.StatusCode
		})
	}
	wg.Wait()
	close(statuses)
	for status := range statuses {
		if status != 202 {
			t.Fatalf("concurrent OTP request returned %d", status)
		}
	}
	if len(messages(t, email)) != 3 {
		t.Fatal("concurrent issuance bypassed the three-email limit")
	}
}

// Expire fixture records through the emulator, never through a production
// endpoint. This tests persisted-expiry enforcement without sleeping five minutes.
func expireRecord(t *testing.T, pk string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := localDynamoClient(t).UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String("shipshape-ft-auth"),
		Key:                       map[string]types.AttributeValue{"pk": &types.AttributeValueMemberS{Value: pk}},
		UpdateExpression:          aws.String("SET expires_at = :expired"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":expired": &types.AttributeValueMemberS{Value: time.Now().Add(-time.Minute).UTC().Format(time.RFC3339Nano)}},
		ConditionExpression:       aws.String("attribute_exists(pk)"),
	})
	if err != nil {
		t.Fatal("cannot expire emulator fixture")
	}
}

func TestPersistedExpiry(t *testing.T) {
	a := newClient(t)
	email := "expiry@example.com"
	code := a.issueOTP(t, email)
	expireRecord(t, "OTP#"+email)
	a.call(t, "POST", "/auth/session", sessionBody(email, code), map[string]string{"Content-Type": "application/json"}, 401)
	session := a.signIn(t, email, a.issueOTP(t, email))
	expireRecord(t, "SESSION#"+email)
	a.call(t, "GET", "/api/me", "", bearer(session.Token), 401)
}

// The Make workflow runs these in separate containers around an actual API
// restart. The private fixture volume is not mounted into the API or emulator.
type restartFixture struct {
	Token string `json:"token"`
	Code  string `json:"code"`
}

func TestRestartPrepare(t *testing.T) {
	if os.Getenv("SHIPSHAPE_FT_PHASE") != "prepare" {
		t.Skip("run by the explicit restart phase in make functional-tests")
	}
	a := newClient(t)
	email := "restart@example.com"
	session := a.signIn(t, email, a.issueOTP(t, email))
	pending := a.issueOTP(t, email)
	data, err := json.Marshal(restartFixture{Token: session.Token, Code: pending})
	if err != nil {
		t.Fatal("cannot encode restart fixture")
	}
	path := os.Getenv("SHIPSHAPE_FT_STATE")
	if path == "" {
		t.Fatal("SHIPSHAPE_FT_STATE is required")
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal("cannot write private restart fixture")
	}
}

func TestRestartVerify(t *testing.T) {
	if os.Getenv("SHIPSHAPE_FT_PHASE") != "verify" {
		t.Skip("run by the explicit restart phase in make functional-tests")
	}
	path := os.Getenv("SHIPSHAPE_FT_STATE")
	if path == "" {
		t.Fatal("SHIPSHAPE_FT_STATE is required")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("restart fixture is missing")
	}
	var fixture restartFixture
	if err := json.Unmarshal(data, &fixture); err != nil || fixture.Token == "" || fixture.Code == "" {
		t.Fatal("invalid restart fixture")
	}
	a := newClient(t)
	a.call(t, "GET", "/api/me", "", bearer(fixture.Token), 200)
	session := a.signIn(t, "restart@example.com", fixture.Code)
	a.call(t, "GET", "/api/me", "", bearer(fixture.Token), 401)
	a.call(t, "DELETE", "/auth/session", "", bearer(session.Token), 204)
	a.call(t, "GET", "/api/me", "", bearer(session.Token), 401)
	// The two pre-restart requests still count: only one further send is allowed.
	a.issueOTP(t, "restart@example.com")
	before := len(messages(t, "restart@example.com"))
	a.call(t, "POST", "/auth/otp", `{"email":"restart@example.com"}`, map[string]string{"Content-Type": "application/json"}, 202)
	if len(messages(t, "restart@example.com")) != before {
		t.Fatal("API restart reset the persisted OTP request budget")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal("cannot remove private restart fixture")
	}
}

// Users are application data edited outside Terraform (the console today, an
// admin API later). This plays the console's part: a USER# item makes an
// account a user, and deleting it revokes them on the very next request.
func TestDataDrivenUsers(t *testing.T) {
	a := newClient(t)
	// Deliberately NOT in SHIPSHAPE_ADMIN_EMAILS, so only a record can admit it.
	email := "datauser@example.com"
	item := map[string]types.AttributeValue{"pk": &types.AttributeValueMemberS{Value: "USER#" + email}}
	db := localDynamoClient(t)
	removeUser := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: aws.String("shipshape-ft-auth"), Key: item}); err != nil {
			t.Fatal("cannot remove user fixture")
		}
	}
	t.Cleanup(removeUser)

	// 1. No record: the generic 202, and no email.
	before := len(messages(t, email))
	a.call(t, "POST", "/auth/otp", fmt.Sprintf(`{"email":%q}`, email), map[string]string{"Content-Type": "application/json"}, 202)
	time.Sleep(400 * time.Millisecond)
	if len(messages(t, email)) != before {
		t.Fatal("an account with no user record was emailed a code")
	}

	// 2. Add the record, exactly as a console edit would.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := db.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String("shipshape-ft-auth"), Item: item}); err != nil {
		t.Fatal("cannot add user fixture")
	}
	session := a.signIn(t, email, a.issueOTP(t, email))
	body, _ := a.call(t, "GET", "/api/me", "", bearer(session.Token), 200)
	var identity struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(body, &identity); err != nil || identity.Email != email {
		t.Fatal("wrong identity for a record-based user")
	}

	// 3. Remove the record: the existing session dies immediately.
	removeUser()
	a.call(t, "GET", "/api/me", "", bearer(session.Token), 401)
	before = len(messages(t, email))
	a.call(t, "POST", "/auth/otp", fmt.Sprintf(`{"email":%q}`, email), map[string]string{"Content-Type": "application/json"}, 202)
	time.Sleep(400 * time.Millisecond)
	if len(messages(t, email)) != before {
		t.Fatal("a removed user was still emailed a code")
	}
}
