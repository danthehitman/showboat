package ses_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awsses "github.com/aws/aws-sdk-go-v2/service/ses"

	"shipshape/internal/infrastructure/email/ses"
)

func TestSESSender(t *testing.T) {
	var called atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Store(true)
		if err := r.ParseForm(); err != nil {
			t.Error("invalid SES request")
			return
		}
		if r.Form.Get("Action") != "SendEmail" || r.Form.Get("Source") != "shipshape@example.com" || r.Form.Get("Destination.ToAddresses.member.1") != "dan@example.com" {
			t.Error("incorrect SES addressing or operation")
		}
		if !strings.Contains(r.Form.Get("Message.Body.Text.Data"), "123456") {
			t.Error("missing OTP in email body")
		}
		w.Header().Set("Content-Type", "text/xml")
		_, _ = io.WriteString(w, `<SendEmailResponse xmlns="http://ses.amazonaws.com/doc/2010-12-01/"><SendEmailResult><MessageId>test-id</MessageId></SendEmailResult></SendEmailResponse>`)
	}))
	defer server.Close()
	client := awsses.NewFromConfig(aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), HTTPClient: server.Client()}, func(o *awsses.Options) { o.BaseEndpoint = aws.String(server.URL) })
	sender := ses.NewSESSender(client, "shipshape@example.com")
	if err := sender.SendOTP(context.Background(), "dan@example.com", "123456", time.Now()); err != nil {
		t.Fatal("SES delivery failed")
	}
	if !called.Load() {
		t.Fatal("SES client did not send a request")
	}
}

func TestSESSenderPropagatesFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `<ErrorResponse><Error><Type>Sender</Type><Code>MessageRejected</Code><Message>Rejected</Message></Error></ErrorResponse>`)
	}))
	defer server.Close()
	client := awsses.NewFromConfig(aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("test", "test", ""), HTTPClient: server.Client()}, func(o *awsses.Options) { o.BaseEndpoint = aws.String(server.URL) })
	if err := ses.NewSESSender(client, "shipshape@example.com").SendOTP(context.Background(), "dan@example.com", "123456", time.Now()); err == nil {
		t.Fatal("SES failure was swallowed")
	}
}
