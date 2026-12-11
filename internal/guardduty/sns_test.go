package guardduty

import (
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
)

func TestFromSNS(t *testing.T) {
	event := events.SNSEvent{
		Records: []events.SNSEventRecord{
			{
				SNS: events.SNSEntity{
					MessageID: "message-1",
					Message:   `{"source":"aws.guardduty","detail-type":"GuardDuty Finding","detail":{"accountId":"test-account","region":"us-east-2","severity":8,"id":"abc123","type":"CryptoCurrency:EC2/BitcoinTool.B!DNS","description":"Something happened"}}`,
				},
			},
		},
	}

	findings, err := FromSNS(event)
	assert.NoError(t, err)
	assert.Equal(t, []Event{
		{
			Detail: EventDetail{
				AccountID:   "test-account",
				Region:      "us-east-2",
				Severity:    8,
				ID:          "abc123",
				Type:        "CryptoCurrency:EC2/BitcoinTool.B!DNS",
				Description: "Something happened",
			},
		},
	}, findings)
}

func TestFromSNSInvalidMessage(t *testing.T) {
	event := events.SNSEvent{
		Records: []events.SNSEventRecord{
			{
				SNS: events.SNSEntity{
					MessageID: "message-1",
					Message:   "not json",
				},
			},
		},
	}

	_, err := FromSNS(event)
	assert.Error(t, err)
}
