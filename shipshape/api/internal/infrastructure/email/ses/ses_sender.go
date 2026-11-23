package ses

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsses "github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"

	"shipshape/internal/core/iface"
)

type SESSender struct {
	client *awsses.Client
	from   string
}

func NewSESSender(client *awsses.Client, from string) *SESSender {
	return &SESSender{client: client, from: from}
}

func (s *SESSender) SendOTP(ctx context.Context, recipient, code string, expires time.Time) error {
	_, err := s.client.SendEmail(ctx, &awsses.SendEmailInput{
		Source:      aws.String(s.from),
		Destination: &types.Destination{ToAddresses: []string{recipient}},
		Message: &types.Message{
			Subject: &types.Content{Data: aws.String("Shipshape sign-in code"), Charset: aws.String("UTF-8")},
			Body:    &types.Body{Text: &types.Content{Data: aws.String(fmt.Sprintf("Your Shipshape verification code is %s. It expires at %s.", code, expires.UTC().Format(time.RFC3339))), Charset: aws.String("UTF-8")}},
		},
	})
	if err != nil {
		return fmt.Errorf("send OTP through SES: %w", err)
	}
	return nil
}

var _ iface.EmailSender = (*SESSender)(nil)
