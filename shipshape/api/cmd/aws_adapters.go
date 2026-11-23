package cmd

import (
	"context"
	"fmt"

	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	awsses "github.com/aws/aws-sdk-go-v2/service/ses"

	"shipshape/internal/core/iface"
	dbdynamo "shipshape/internal/infrastructure/dynamodb"
	sesemail "shipshape/internal/infrastructure/email/ses"
)

// Helpers shared by the two AWS-backed providers. They receive already-built
// clients, never config, so they cannot branch on the backend: which endpoint
// and credentials a client uses is decided by the provider that built it.

// newAuthStore builds the DynamoDB store and verifies its table before use.
func newAuthStore(ctx context.Context, client *awsdynamodb.Client, table string) (*dbdynamo.AuthStore, error) {
	store := dbdynamo.NewAuthStore(client, table)
	if err := store.CheckReady(ctx); err != nil {
		return nil, err
	}
	return store, nil
}

// newSESSender verifies the sender identity before returning the SES sender.
func newSESSender(ctx context.Context, client *awsses.Client, identity, from string) (iface.EmailSender, error) {
	out, err := client.GetIdentityVerificationAttributes(ctx, &awsses.GetIdentityVerificationAttributesInput{Identities: []string{identity}})
	if err != nil {
		return nil, fmt.Errorf("check SES identity: %w", err)
	}
	if out.VerificationAttributes[identity].VerificationStatus != "Success" {
		return nil, fmt.Errorf("SES sender identity is not verified")
	}
	return sesemail.NewSESSender(client, from), nil
}
