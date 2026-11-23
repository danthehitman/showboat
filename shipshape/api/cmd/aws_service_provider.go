package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	awsses "github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"shipshape/internal/application/service"
	"shipshape/internal/core/iface"
	dbdynamo "shipshape/internal/infrastructure/dynamodb"
	"shipshape/internal/infrastructure/parameterstore"
	"shipshape/internal/web/config"
)

// AWSServiceProvider targets real AWS from the Lambda runtime using the
// execution role's credentials and standard regional endpoints. config.Load has
// already forbidden endpoint overrides and dev mode for this backend. The OTP
// key comes from an SSM SecureString, never from configuration.
type AWSServiceProvider struct {
	authService iface.AuthService
}

func NewAWSServiceProvider(ctx context.Context, cfg config.Config, logger *slog.Logger) (*AWSServiceProvider, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(cfg.AWSRegion),
		awsconfig.WithHTTPClient(&http.Client{Timeout: 5 * time.Second}),
		awsconfig.WithRetryMaxAttempts(3),
		awsconfig.WithSharedConfigFiles([]string{}),
		awsconfig.WithSharedCredentialsFiles([]string{}),
	)
	if err != nil {
		return nil, fmt.Errorf("load AWS runtime configuration: %w", err)
	}
	key, err := parameterstore.LoadOTPKey(ctx, ssm.NewFromConfig(awsCfg), cfg.OTPKeyParameter)
	if err != nil {
		return nil, err
	}
	db := awsdynamodb.NewFromConfig(awsCfg)
	store, err := newAuthStore(ctx, db, cfg.AuthTable)
	if err != nil {
		return nil, err
	}
	sender, err := newSESSender(ctx, awsses.NewFromConfig(awsCfg), cfg.SESIdentity, cfg.EmailFrom)
	if err != nil {
		return nil, err
	}
	logger.Info("AWS adapters initialized", "backend", cfg.Backend)
	users := dbdynamo.NewUserStore(db, cfg.AuthTable)
	authService := service.NewAuthService(store, users, sender, cfg.AdminEmails, key, time.Now)
	return &AWSServiceProvider{authService: authService}, nil
}

func (p *AWSServiceProvider) GetAuthService() iface.AuthService {
	return p.authService
}

var _ ServiceProvider = (*AWSServiceProvider)(nil)
