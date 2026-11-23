//go:build functional && lambda_local

// Package lambda_test checks only the packaged Lambda runtime boundary.
// The full HTTP/SES/DynamoDB functional suite is intentionally separate.
package lambda_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
)

func TestPackagedLambdaRuntime(t *testing.T) {
	endpoint := os.Getenv("SHIPSHAPE_LAMBDA_INVOKE_URL")
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "http" || (parsed.Hostname() != "lambda" && parsed.Hostname() != "localhost" && parsed.Hostname() != "127.0.0.1") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path != "/2015-03-31/functions/function/invocations" {
		t.Fatal("SHIPSHAPE_LAMBDA_INVOKE_URL must explicitly target the local RIE invocation endpoint")
	}
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	event := events.APIGatewayV2HTTPRequest{Version: "2.0", RawPath: "/healthz", RouteKey: "$default", Headers: map[string]string{"host": "localhost"}}
	event.RequestContext.HTTP.Method = "GET"
	event.RequestContext.HTTP.SourceIP = "192.0.2.30"
	invoke := func() (events.APIGatewayV2HTTPResponse, error) {
		payload, err := json.Marshal(event)
		if err != nil {
			return events.APIGatewayV2HTTPResponse{}, err
		}
		response, err := client.Post(endpoint, "application/json", bytes.NewReader(payload))
		if err != nil {
			return events.APIGatewayV2HTTPResponse{}, err
		}
		defer response.Body.Close()
		if response.StatusCode != 200 {
			return events.APIGatewayV2HTTPResponse{}, fmt.Errorf("RIE returned HTTP %d", response.StatusCode)
		}
		var result events.APIGatewayV2HTTPResponse
		if err := json.NewDecoder(io.LimitReader(response.Body, 64*1024)).Decode(&result); err != nil {
			return result, fmt.Errorf("invalid Lambda response")
		}
		if result.StatusCode == 0 {
			return result, fmt.Errorf("runtime returned an invocation error rather than an HTTP response")
		}
		return result, nil
	}
	// Only connection/startup errors are retried. A reachable runtime returning
	// malformed/error output is a real failure, not hidden by polling.
	deadline := time.Now().Add(30 * time.Second)
	var response events.APIGatewayV2HTTPResponse
	for {
		response, err = invoke()
		if err == nil {
			break
		}
		if _, ok := err.(*url.Error); !ok || time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if response.StatusCode != 200 || response.Body != "{\"status\":\"ok\"}\n" || response.IsBase64Encoded {
		t.Fatal("packaged Lambda failed health invocation")
	}
	headers := http.Header{}
	for name, value := range response.Headers {
		headers.Set(name, value)
	}
	if headers.Get("X-Request-ID") == "" || headers.Get("Cache-Control") != "no-store" || len(response.Cookies) != 0 {
		t.Fatal("runtime lost HTTP response protections")
	}
	// A warm invocation must preserve the non-root path and auth failure response
	// without relying on API Gateway's {proxy+} path parameter.
	event.RawPath = "/api/me"
	response, err = invoke()
	if err != nil || response.StatusCode != 401 {
		t.Fatal("warm Lambda invocation did not enforce authentication")
	}
}
