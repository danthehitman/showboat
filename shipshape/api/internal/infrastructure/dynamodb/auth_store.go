package dynamodb

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"shipshape/internal/core/iface"
	"shipshape/internal/core/model"
)

const maxAttempts = 16

type AuthStore struct {
	client *awsdynamodb.Client
	table  string
}

func NewAuthStore(client *awsdynamodb.Client, table string) *AuthStore {
	return &AuthStore{client: client, table: table}
}

// Infrastructure records own DynamoDB representations; core remains untagged.
type otpRecord struct {
	PK        string      `dynamodbav:"pk"`
	Version   int64       `dynamodbav:"version"`
	Digest    []byte      `dynamodbav:"digest"`
	ExpiresAt time.Time   `dynamodbav:"expires_at"`
	Attempts  int         `dynamodbav:"attempts"`
	Requests  []time.Time `dynamodbav:"requests"`
	TTL       int64       `dynamodbav:"ttl"`
}

type sessionRecord struct {
	PK        string    `dynamodbav:"pk"`
	Email     string    `dynamodbav:"email"`
	Digest    []byte    `dynamodbav:"digest"`
	ExpiresAt time.Time `dynamodbav:"expires_at"`
	TTL       int64     `dynamodbav:"ttl"`
}

func key(pk string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{"pk": &types.AttributeValueMemberS{Value: pk}}
}
func tokenKey(digest [32]byte) string { return "TOKEN#" + hex.EncodeToString(digest[:]) }
func sessionKey(email string) string  { return "SESSION#" + email }

func (s *AuthStore) get(ctx context.Context, pk string, dst any) (bool, error) {
	out, err := s.client.GetItem(ctx, &awsdynamodb.GetItemInput{TableName: aws.String(s.table), Key: key(pk), ConsistentRead: aws.Bool(true)})
	if err != nil {
		return false, fmt.Errorf("read auth state: %w", err)
	}
	if len(out.Item) == 0 {
		return false, nil
	}
	if err := attributevalue.UnmarshalMap(out.Item, dst); err != nil {
		return false, fmt.Errorf("decode auth state: %w", err)
	}
	return true, nil
}

// UpdateOTP uses strongly consistent reads and version-conditional writes.
// A transition is re-evaluated against fresh state after a conflict.
func (s *AuthStore) UpdateOTP(ctx context.Context, email string, update func(*model.OTPState)) error {
	for attempt := range maxAttempts {
		var record otpRecord
		exists, err := s.get(ctx, "OTP#"+email, &record)
		if err != nil {
			return err
		}
		var digest [32]byte
		copy(digest[:], record.Digest)
		state := model.OTPState{Digest: digest, ExpiresAt: record.ExpiresAt, Attempts: record.Attempts, Requests: append([]time.Time(nil), record.Requests...)}
		before := state
		before.Requests = append([]time.Time(nil), state.Requests...)
		update(&state)
		if reflect.DeepEqual(before, state) {
			return nil
		}
		next := otpRecord{PK: "OTP#" + email, Version: record.Version + 1, Digest: state.Digest[:], ExpiresAt: state.ExpiresAt, Attempts: state.Attempts, Requests: state.Requests, TTL: time.Now().Add(24 * time.Hour).Unix()}
		item, err := attributevalue.MarshalMap(next)
		if err != nil {
			return err
		}
		input := &awsdynamodb.PutItemInput{TableName: aws.String(s.table), Item: item, ConditionExpression: aws.String("attribute_not_exists(pk)")}
		if exists {
			input.ConditionExpression = aws.String("#version = :version")
			input.ExpressionAttributeNames = map[string]string{"#version": "version"}
			input.ExpressionAttributeValues = map[string]types.AttributeValue{":version": &types.AttributeValueMemberN{Value: fmt.Sprint(record.Version)}}
		}
		_, err = s.client.PutItem(ctx, input)
		if err == nil {
			return nil
		}
		var conflict *types.ConditionalCheckFailedException
		if !errors.As(err, &conflict) {
			return fmt.Errorf("save OTP state: %w", err)
		}
		if err := pause(ctx, attempt); err != nil {
			return err
		}
	}
	return fmt.Errorf("OTP state conflict retry budget exhausted")
}

func pause(ctx context.Context, attempt int) error {
	delay := time.Duration(1+rand.IntN(10)+(attempt*2)) * time.Millisecond
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// ReplaceSession atomically publishes a token lookup and the user's current
// session. Old token lookups may remain until TTL cleanup, but cannot authorize
// unless they match the current session digest.
func (s *AuthStore) ReplaceSession(ctx context.Context, session model.Session) error {
	record := sessionRecord{PK: sessionKey(session.Email), Email: session.Email, Digest: session.Digest[:], ExpiresAt: session.ExpiresAt, TTL: session.ExpiresAt.Unix()}
	current, err := attributevalue.MarshalMap(record)
	if err != nil {
		return err
	}
	record.PK = tokenKey(session.Digest)
	lookup, err := attributevalue.MarshalMap(record)
	if err != nil {
		return err
	}
	input := &awsdynamodb.TransactWriteItemsInput{TransactItems: []types.TransactWriteItem{
		{Put: &types.Put{TableName: aws.String(s.table), Item: current}},
		{Put: &types.Put{TableName: aws.String(s.table), Item: lookup, ConditionExpression: aws.String("attribute_not_exists(pk)")}},
	}}
	for attempt := range maxAttempts {
		_, err = s.client.TransactWriteItems(ctx, input)
		if err == nil {
			return nil
		}
		var cancelled *types.TransactionCanceledException
		if !errors.As(err, &cancelled) {
			return fmt.Errorf("replace session: %w", err)
		}
		retry := false
		for _, reason := range cancelled.CancellationReasons {
			if aws.ToString(reason.Code) == "TransactionConflict" {
				retry = true
			}
		}
		if !retry {
			return fmt.Errorf("replace session transaction rejected: %w", err)
		}
		if err := pause(ctx, attempt); err != nil {
			return err
		}
	}
	return fmt.Errorf("session conflict retry budget exhausted")
}

func (s *AuthStore) FindSession(ctx context.Context, digest [32]byte) (*model.Session, error) {
	var lookup sessionRecord
	exists, err := s.get(ctx, tokenKey(digest), &lookup)
	if err != nil || !exists {
		return nil, err
	}
	var current sessionRecord
	exists, err = s.get(ctx, sessionKey(lookup.Email), &current)
	if err != nil || !exists {
		return nil, err
	}
	if !bytes.Equal(current.Digest, digest[:]) {
		return nil, nil
	}
	return &model.Session{Email: current.Email, Digest: digest, ExpiresAt: current.ExpiresAt}, nil
}

// DeleteSession must not revoke a newer session when given an old token.
// Deleting the current-user record is conditional; deleting its token lookup
// is idempotent. A failure between deletes is safe: the current record is gone.
func (s *AuthStore) DeleteSession(ctx context.Context, digest [32]byte) error {
	var lookup sessionRecord
	exists, err := s.get(ctx, tokenKey(digest), &lookup)
	if err != nil || !exists {
		return err
	}
	_, err = s.client.DeleteItem(ctx, &awsdynamodb.DeleteItemInput{
		TableName: aws.String(s.table), Key: key(sessionKey(lookup.Email)),
		ConditionExpression:       aws.String("digest = :digest"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":digest": &types.AttributeValueMemberB{Value: digest[:]}},
	})
	var conflict *types.ConditionalCheckFailedException
	if err != nil && !errors.As(err, &conflict) {
		return fmt.Errorf("revoke session: %w", err)
	}
	_, err = s.client.DeleteItem(ctx, &awsdynamodb.DeleteItemInput{TableName: aws.String(s.table), Key: key(tokenKey(digest))})
	if err != nil {
		return fmt.Errorf("remove token lookup: %w", err)
	}
	return nil
}

// CheckReady verifies the configured table before the API starts accepting traffic.
func (s *AuthStore) CheckReady(ctx context.Context) error {
	out, err := s.client.DescribeTable(ctx, &awsdynamodb.DescribeTableInput{TableName: aws.String(s.table)})
	if err != nil {
		return fmt.Errorf("describe auth table: %w", err)
	}
	if out.Table == nil || out.Table.TableStatus != types.TableStatusActive {
		return fmt.Errorf("auth table is not active")
	}
	if len(out.Table.KeySchema) != 1 || aws.ToString(out.Table.KeySchema[0].AttributeName) != "pk" || out.Table.KeySchema[0].KeyType != types.KeyTypeHash {
		return fmt.Errorf("auth table must have a single partition key named pk")
	}
	for _, attribute := range out.Table.AttributeDefinitions {
		if aws.ToString(attribute.AttributeName) == "pk" && attribute.AttributeType == types.ScalarAttributeTypeS {
			return nil
		}
	}
	return fmt.Errorf("auth table partition key pk must be a string")
}

var _ iface.AuthStore = (*AuthStore)(nil)
