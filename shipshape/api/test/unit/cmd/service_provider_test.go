package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"shipshape/cmd"
	"shipshape/internal/web/config"
)

// fakeAWS stands in for LocalStack: DynamoDB (JSON, X-Amz-Target) and SES v1
// (query protocol) on one endpoint, as the local provider expects. These tests
// never construct the real-AWS provider, which would use the default credential
// chain and could reach a developer's actual account.
type fakeAWS struct {
	server      *httptest.Server
	tableExists bool
	identity    string          // verification status returned for the sender identity
	members     map[string]bool // USER# items that exist, keyed by partition key
	requests    atomic.Int32
	sends       atomic.Int32
}

func newFakeAWS(t *testing.T, tableExists bool, identityStatus string) *fakeAWS {
	t.Helper()
	f := &fakeAWS{tableExists: tableExists, identity: identityStatus}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAWS) serve(w http.ResponseWriter, r *http.Request) {
	f.requests.Add(1)
	if target := r.Header.Get("X-Amz-Target"); target != "" {
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		switch {
		case strings.HasSuffix(target, ".DescribeTable"):
			if !f.tableExists {
				w.WriteHeader(400)
				_, _ = io.WriteString(w, `{"__type":"com.amazonaws.dynamodb.v20120810#ResourceNotFoundException","message":"missing"}`)
				return
			}
			_, _ = io.WriteString(w, `{"Table":{"TableStatus":"ACTIVE","KeySchema":[{"AttributeName":"pk","KeyType":"HASH"}],"AttributeDefinitions":[{"AttributeName":"pk","AttributeType":"S"}]}}`)
		case strings.HasSuffix(target, ".GetItem"):
			var request struct{ Key map[string]map[string]string }
			_ = json.NewDecoder(r.Body).Decode(&request)
			if pk := request.Key["pk"]["S"]; f.members[pk] {
				_, _ = fmt.Fprintf(w, `{"Item":{"pk":{"S":%q}}}`, pk)
				return
			}
			_, _ = io.WriteString(w, `{}`)
		default: // PutItem
			_, _ = io.WriteString(w, `{}`)
		}
		return
	}
	_ = r.ParseForm()
	w.Header().Set("Content-Type", "text/xml")
	switch r.Form.Get("Action") {
	case "GetIdentityVerificationAttributes":
		_, _ = fmt.Fprintf(w, `<GetIdentityVerificationAttributesResponse xmlns="http://ses.amazonaws.com/doc/2010-12-01/"><GetIdentityVerificationAttributesResult><VerificationAttributes><entry><key>%s</key><value><VerificationStatus>%s</VerificationStatus></value></entry></VerificationAttributes></GetIdentityVerificationAttributesResult><ResponseMetadata><RequestId>r</RequestId></ResponseMetadata></GetIdentityVerificationAttributesResponse>`, r.Form.Get("Identities.member.1"), f.identity)
	case "SendEmail":
		f.sends.Add(1)
		_, _ = io.WriteString(w, `<SendEmailResponse xmlns="http://ses.amazonaws.com/doc/2010-12-01/"><SendEmailResult><MessageId>id</MessageId></SendEmailResult><ResponseMetadata><RequestId>r</RequestId></ResponseMetadata></SendEmailResponse>`)
	default:
		w.WriteHeader(400)
	}
}

func localConfig(endpoint string, logOTP bool) config.Config {
	return config.Config{
		Backend: config.BackendLocalAWS, AWSEndpoint: endpoint, AWSRegion: "us-east-1",
		AuthTable: "test-auth", EmailFrom: "shipshape@example.com", SESIdentity: "shipshape@example.com",
		AdminEmails: []string{"dan@example.com"}, OTPKey: [32]byte{1}, DevLogOTP: logOTP,
	}
}

func jsonLogger(buffer *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buffer, nil))
}

// otpLogs returns the logged development OTP records.
func otpLogs(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(buffer.Bytes()))
	var found []map[string]any
	for {
		var record map[string]any
		if err := decoder.Decode(&record); err != nil {
			return found
		}
		if record["msg"] == "DEVELOPMENT ONLY: email OTP" {
			found = append(found, record)
		}
	}
}

func TestMemoryProviderWiresWorkingAuthentication(t *testing.T) {
	var buffer bytes.Buffer
	provider, err := cmd.NewServiceProvider(context.Background(), config.Config{Backend: config.BackendMemory, AdminEmails: []string{"dan@example.com"}}, jsonLogger(&buffer))
	if err != nil || provider == nil {
		t.Fatal("memory provider was not created")
	}
	auth := provider.GetAuthService()
	if err := auth.RequestOTP(context.Background(), "dan@example.com"); err != nil {
		t.Fatal(err)
	}
	logs := otpLogs(t, &buffer)
	if len(logs) != 1 {
		t.Fatal("memory mode must log the development OTP")
	}
	token, _, err := auth.CreateSession(context.Background(), "dan@example.com", logs[0]["otp"].(string))
	if err != nil {
		t.Fatal("logged code did not sign in")
	}
	principal, err := auth.Authenticate(context.Background(), token)
	if err != nil || principal.Email != "dan@example.com" {
		t.Fatal("provider wiring did not produce a working session")
	}
}

func TestUnsupportedBackendIsRejectedWithoutAProvider(t *testing.T) {
	provider, err := cmd.NewServiceProvider(context.Background(), config.Config{Backend: "bogus"}, jsonLogger(&bytes.Buffer{}))
	if err == nil || provider != nil {
		t.Fatal("an unknown backend must fail without returning a (possibly typed-nil) provider")
	}
}

func TestLocalAWSFailsClosedInsteadOfFallingBack(t *testing.T) {
	for _, tc := range []struct {
		name        string
		tableExists bool
		identity    string
	}{
		{"missing table", false, "Success"},
		{"unverified sender", true, "Pending"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := newFakeAWS(t, tc.tableExists, tc.identity)
			provider, err := cmd.NewServiceProvider(context.Background(), localConfig(fake.server.URL, false), jsonLogger(&bytes.Buffer{}))
			if err == nil || provider != nil {
				t.Fatal("unready dependencies must fail startup, not downgrade to memory")
			}
			if fake.requests.Load() == 0 {
				t.Fatal("the provider never contacted its configured endpoint")
			}
		})
	}
}

func TestLocalAWSDevOTPLoggingFollowsTheOptIn(t *testing.T) {
	for _, tc := range []struct {
		name   string
		logOTP bool
		logged int
	}{{"opted in", true, 1}, {"default", false, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			fake := newFakeAWS(t, true, "Success")
			var buffer bytes.Buffer
			provider, err := cmd.NewServiceProvider(context.Background(), localConfig(fake.server.URL, tc.logOTP), jsonLogger(&buffer))
			if err != nil {
				t.Fatal(err)
			}
			if err := provider.GetAuthService().RequestOTP(context.Background(), "dan@example.com"); err != nil {
				t.Fatal(err)
			}
			if fake.sends.Load() != 1 {
				t.Fatal("the OTP email must be delivered whether or not it is also logged")
			}
			if got := len(otpLogs(t, &buffer)); got != tc.logged {
				t.Fatalf("logged %d OTP records, want %d", got, tc.logged)
			}
		})
	}
}

// Users are data: a USER# item in the auth table, not configuration, lets an
// account sign in. This proves the provider wires the DynamoDB user store.
func TestLocalAWSProviderConsultsUserRecords(t *testing.T) {
	fake := newFakeAWS(t, true, "Success")
	fake.members = map[string]bool{"USER#member@example.com": true}
	provider, err := cmd.NewServiceProvider(context.Background(), localConfig(fake.server.URL, false), jsonLogger(&bytes.Buffer{}))
	if err != nil {
		t.Fatal(err)
	}
	auth := provider.GetAuthService()
	if err := auth.RequestOTP(context.Background(), "member@example.com"); err != nil || fake.sends.Load() != 1 {
		t.Fatal("a USER# record must allow sign-in")
	}
	if err := auth.RequestOTP(context.Background(), "stranger@example.com"); err != nil || fake.sends.Load() != 1 {
		t.Fatal("an account with no record and not an administrator must not be emailed")
	}
}
