package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"shipshape/internal/core/iface"
	"shipshape/internal/core/model"
)

// UserStore reads user records from the auth table. A user is the existence of
// an item whose partition key is "USER#<lowercase email>"; other attributes are
// ignored. Items are application data, edited outside Terraform (console now, an
// admin API later), so Terraform never manages or drifts on them.
type UserStore struct {
	client *awsdynamodb.Client
	table  string
}

func NewUserStore(client *awsdynamodb.Client, table string) *UserStore {
	return &UserStore{client: client, table: table}
}

func userKey(email string) string { return "USER#" + email }

// FindUser uses a strongly consistent read so removing a user takes effect on
// the very next request rather than after an eventual-consistency delay.
func (s *UserStore) FindUser(ctx context.Context, email string) (*model.User, error) {
	out, err := s.client.GetItem(ctx, &awsdynamodb.GetItemInput{TableName: aws.String(s.table), Key: key(userKey(email)), ConsistentRead: aws.Bool(true)})
	if err != nil {
		return nil, fmt.Errorf("read user: %w", err)
	}
	if len(out.Item) == 0 {
		return nil, nil
	}
	return &model.User{Email: email}, nil
}

var _ iface.UserStore = (*UserStore)(nil)
