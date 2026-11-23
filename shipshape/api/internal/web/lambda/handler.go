// Package lambdahandler adapts API Gateway HTTP API payload-v2 events to HTTP.
// It also accepts Function URL events with that shape; v1/ALB events are unsupported.
package lambdahandler

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

// NewHandler preserves RawPath rather than depending on a {proxy+} parameter.
// The shared HTTP handler still owns all routing and authorization decisions.
func NewHandler(handler http.Handler) func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	proxy := httpadapter.NewV2(handler)
	return func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		if event.Version != "2.0" || !strings.HasPrefix(event.RawPath, "/") || event.RequestContext.HTTP.Method == "" {
			return events.APIGatewayV2HTTPResponse{}, fmt.Errorf("expected an HTTP API payload-v2 event with rawPath and HTTP method")
		}
		return proxy.ProxyWithContext(ctx, event)
	}
}
