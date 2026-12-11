package account

import (
	"context"
	"fmt"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/organizations"
)

// DescribeAccountAPI used to look up account details from AWS Organizations.
type DescribeAccountAPI interface {
	DescribeAccount(ctx context.Context, params *organizations.DescribeAccountInput, optFns ...func(*organizations.Options)) (*organizations.DescribeAccountOutput, error)
}

// Namer resolves AWS account IDs to the account names stored in AWS Organizations.
type Namer struct {
	client DescribeAccountAPI
	mu     sync.Mutex
	cache  map[string]string
}

// NewNamer returns a Namer which caches names between Lambda invocations.
func NewNamer(client DescribeAccountAPI) *Namer {
	return &Namer{
		client: client,
		cache:  make(map[string]string),
	}
}

// Name returns the name of the account.
func (n *Namer) Name(ctx context.Context, id string) (string, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if name, ok := n.cache[id]; ok {
		return name, nil
	}

	resp, err := n.client.DescribeAccount(ctx, &organizations.DescribeAccountInput{
		AccountId: &id,
	})
	if err != nil {
		return "", fmt.Errorf("failed to describe account: %w", err)
	}

	if resp.Account == nil || resp.Account.Name == nil {
		return "", fmt.Errorf("account %s has no name", id)
	}

	n.cache[id] = *resp.Account.Name

	return *resp.Account.Name, nil
}

// Label for an account eg. "skpr-test (<account id>)". Falls back to the ID when the name is unknown.
func Label(id, name string) string {
	if name == "" {
		return id
	}

	return fmt.Sprintf("%s (%s)", name, id)
}
