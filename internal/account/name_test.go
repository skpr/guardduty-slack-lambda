package account

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/organizations"
	"github.com/aws/aws-sdk-go-v2/service/organizations/types"
	"github.com/stretchr/testify/assert"
)

type mockClient struct {
	calls int
	err   error
}

func (m *mockClient) DescribeAccount(_ context.Context, params *organizations.DescribeAccountInput, _ ...func(*organizations.Options)) (*organizations.DescribeAccountOutput, error) {
	m.calls++

	if m.err != nil {
		return nil, m.err
	}

	return &organizations.DescribeAccountOutput{
		Account: &types.Account{
			Id:   params.AccountId,
			Name: aws.String("skpr-test"),
		},
	}, nil
}

func TestName(t *testing.T) {
	client := &mockClient{}
	namer := NewNamer(client)

	name, err := namer.Name(context.TODO(), "test-account")
	assert.NoError(t, err)
	assert.Equal(t, "skpr-test", name)

	// Second lookup is served from the cache.
	name, err = namer.Name(context.TODO(), "test-account")
	assert.NoError(t, err)
	assert.Equal(t, "skpr-test", name)
	assert.Equal(t, 1, client.calls)
}

func TestNameError(t *testing.T) {
	namer := NewNamer(&mockClient{err: errors.New("access denied")})

	_, err := namer.Name(context.TODO(), "test-account")
	assert.Error(t, err)
}

func TestLabel(t *testing.T) {
	assert.Equal(t, "skpr-test (test-account)", Label("test-account", "skpr-test"))
	assert.Equal(t, "test-account", Label("test-account", ""))
}
