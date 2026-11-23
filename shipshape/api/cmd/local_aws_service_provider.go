package cmd

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	awsses "github.com/aws/aws-sdk-go-v2/service/ses"

	"shipshape/internal/application/service"
	"shipshape/internal/core/iface"
	dbdynamo "shipshape/internal/infrastructure/dynamodb"
	"shipshape/internal/infrastructure/email"
	"shipshape/internal/web/config"
)

// LocalAWSServiceProvider targets the LocalStack emulator with explicit
// endpoints and static fake credentials. It never consults AWS's default
// credential or endpoint resolution, so it cannot reach a real account.
type LocalAWSServiceProvider struct {
	authService iface.AuthService
}

func NewLocalAWSServiceProvider(ctx context.Context, cfg config.Config, logger *slog.Logger) (*LocalAWSServiceProvider, error) {
	awsCfg := aws.Config{
		Region:           cfg.AWSRegion,
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
		HTTPClient:       &http.Client{Timeout: 5 * time.Second},
		RetryMaxAttempts: 3,
	}
	endpoint := aws.String(cfg.AWSEndpoint)

	db := awsdynamodb.NewFromConfig(awsCfg, func(o *awsdynamodb.Options) { o.BaseEndpoint = endpoint })
	store, err := newAuthStore(ctx, db, cfg.AuthTable)
	if err != nil {
		return nil, err
	}
	sender, err := newSESSender(ctx, awsses.NewFromConfig(awsCfg, func(o *awsses.Options) { o.BaseEndpoint = endpoint }), cfg.SESIdentity, cfg.EmailFrom)
	if err != nil {
		return nil, err
	}
	// Local convenience only: also log successfully delivered codes.
	if cfg.DevLogOTP {
		sender = email.DevLoggingSender{Sender: sender, Logger: logger}
		logger.Warn("DEVELOPMENT ONLY: delivered OTPs will be logged; do not share these logs")
	}
	logger.Info("AWS adapters initialized", "backend", cfg.Backend)
	users := dbdynamo.NewUserStore(db, cfg.AuthTable)
	authService := service.NewAuthService(store, users, sender, cfg.AdminEmails, cfg.OTPKey, time.Now)
	return &LocalAWSServiceProvider{authService: authService}, nil
}

func (p *LocalAWSServiceProvider) GetAuthService() iface.AuthService {
	return p.authService
}

var _ ServiceProvider = (*LocalAWSServiceProvider)(nil)
