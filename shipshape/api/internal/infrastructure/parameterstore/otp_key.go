// Package parameterstore loads runtime secrets without involving Terraform state.
package parameterstore

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// LoadOTPKey is a startup operation. Never log the parameter value or return it
// in diagnostics; only the decoded key is passed to the authentication service.
func LoadOTPKey(ctx context.Context, client *ssm.Client, name string) ([32]byte, error) {
	var key [32]byte
	out, err := client.GetParameter(ctx, &ssm.GetParameterInput{Name: aws.String(name), WithDecryption: aws.Bool(true)})
	if err != nil {
		return key, fmt.Errorf("load OTP key parameter: %w", err)
	}
	if out.Parameter == nil || out.Parameter.Type != "SecureString" {
		return key, fmt.Errorf("OTP key parameter must be a SecureString")
	}
	raw, err := hex.DecodeString(strings.TrimSpace(aws.ToString(out.Parameter.Value)))
	if err != nil || len(raw) != len(key) {
		return key, fmt.Errorf("OTP key parameter must contain a 32-byte hex key")
	}
	copy(key[:], raw)
	return key, nil
}
