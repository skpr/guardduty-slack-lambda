package slack

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/skpr/guardduty-slack-lambda/internal/guardduty"
)

func TestNewMessage(t *testing.T) {
	detail := guardduty.EventDetail{
		AccountID:   "test-account",
		Region:      "us-east-2",
		Severity:    5.3,
		ID:          "abc123",
		Type:        "Recon:EC2/PortProbeUnprotectedPort",
		Description: "Something happened",
	}

	message := NewMessage(detail, "skpr-test")

	var context []string
	for _, element := range message.Blocks[1].Elements {
		context = append(context, *element.Text)
	}

	assert.Equal(t, []string{
		"*Account* = skpr-test (test-account)",
		"*Region* = us-east-2",
		"*Severity* = 5.3",
		"*ID* = abc123",
		"*Type* = Recon:EC2/PortProbeUnprotectedPort",
	}, context)
	assert.Equal(t, "Something happened", message.Blocks[2].Text.Text)
}
