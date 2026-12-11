package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/organizations"

	"github.com/skpr/guardduty-slack-lambda/internal/account"
	"github.com/skpr/guardduty-slack-lambda/internal/guardduty"
	"github.com/skpr/guardduty-slack-lambda/internal/slack"
	"github.com/skpr/guardduty-slack-lambda/internal/util"
)

var (
	// GitVersion overridden at build time by:
	//   -ldflags="-X main.GitVersion=${VERSION}"
	GitVersion string
)

func main() {
	cfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("failed to load AWS config: %s", err)
	}

	// Created once so account names are cached between invocations.
	namer := account.NewNamer(organizations.NewFromConfig(cfg))

	lambda.Start(func(ctx context.Context, event guardduty.Event) error {
		return HandleLambdaEvent(ctx, namer, event)
	})
}

// HandleLambdaEvent will respond to a GuardDuty finding and send a message to Slack.
func HandleLambdaEvent(ctx context.Context, namer *account.Namer, event guardduty.Event) error {
	log.Printf("Running Lambda (%s)\n", GitVersion)

	config, err := util.LoadConfig(".")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	errs := config.Validate()
	if len(errs) > 0 {
		return fmt.Errorf("configuration error: %s", strings.Join(errs, "\n"))
	}

	// The account name is a nice to have. Still notify if it can't be looked up.
	name, err := namer.Name(ctx, event.Detail.AccountID)
	if err != nil {
		log.Printf("Failed to look up name for account %s: %s\n", event.Detail.AccountID, err)
	}

	log.Println("Sending Slack message for finding ID:", event.Detail.ID)

	err = slack.PostMessage(config, slack.NewMessage(event.Detail, name))
	if err != nil {
		return fmt.Errorf("failed to post Slack message: %w", err)
	}

	log.Println("Function complete")

	return nil
}
