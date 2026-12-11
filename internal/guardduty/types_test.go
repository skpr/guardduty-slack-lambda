package guardduty

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshalEvent(t *testing.T) {
	data := []byte(`{
		"version": "0",
		"source": "aws.guardduty",
		"detail-type": "GuardDuty Finding",
		"account": "admin-account",
		"region": "ap-southeast-2",
		"detail": {
			"accountId": "test-account",
			"region": "us-east-2",
			"severity": 5.3,
			"id": "abc123",
			"type": "Recon:EC2/PortProbeUnprotectedPort",
			"description": "Something happened"
		}
	}`)

	var event Event
	assert.NoError(t, json.Unmarshal(data, &event))
	assert.Equal(t, EventDetail{
		AccountID:   "test-account",
		Region:      "us-east-2",
		Severity:    5.3,
		ID:          "abc123",
		Type:        "Recon:EC2/PortProbeUnprotectedPort",
		Description: "Something happened",
	}, event.Detail)
}
