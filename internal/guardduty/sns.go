package guardduty

import (
	"encoding/json"
	"fmt"

	"github.com/aws/aws-lambda-go/events"
)

// FromSNS extracts the GuardDuty findings which EventBridge published to an SNS topic.
func FromSNS(event events.SNSEvent) ([]Event, error) {
	findings := make([]Event, 0, len(event.Records))

	for _, record := range event.Records {
		var finding Event

		err := json.Unmarshal([]byte(record.SNS.Message), &finding)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal SNS message %s: %w", record.SNS.MessageID, err)
		}

		findings = append(findings, finding)
	}

	return findings, nil
}
