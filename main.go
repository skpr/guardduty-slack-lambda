package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/aws/aws-lambda-go/events"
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

	lambda.Start(func(ctx context.Context, event events.SNSEvent) error {
		return HandleLambdaEvent(ctx, namer, event)
	})
}

// HandleLambdaEvent will respond to GuardDuty findings published to SNS and send a message to Slack for each.
func HandleLambdaEvent(ctx context.Context, namer *account.Namer, event events.SNSEvent) error {
	log.Printf("Running Lambda (%s)\n", GitVersion)

	config, err := util.LoadConfig(".")
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	errs := config.Validate()
	if len(errs) > 0 {
		return fmt.Errorf("configuration error: %s", strings.Join(errs, "\n"))
	}

	findings, err := guardduty.FromSNS(event)
	if err != nil {
		return fmt.Errorf("failed to read findings: %w", err)
	}

	var postErrs []error

	for _, finding := range findings {
		// The account name is a nice to have. Still notify if it can't be looked up.
		name, err := namer.Name(ctx, finding.Detail.AccountID)
		if err != nil {
			log.Printf("Failed to look up name for account %s: %s\n", finding.Detail.AccountID, err)
		}

		log.Println("Sending Slack message for finding ID:", finding.Detail.ID)

		err = slack.PostMessage(config, slack.NewMessage(finding.Detail, name))
		if err != nil {
			postErrs = append(postErrs, fmt.Errorf("failed to post Slack message for finding %s: %w", finding.Detail.ID, err))
		}
	}

	if len(postErrs) > 0 {
		return errors.Join(postErrs...)
	}

	log.Println("Function complete")

	return nil
}
