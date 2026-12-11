# GuardDuty Slack Lambda

Posts GuardDuty findings to Slack.

Deployed in the GuardDuty delegated administrator account, which receives findings for every account in the AWS Organization.
EventBridge publishes findings to an SNS topic in each region, and the Lambda subscribes to every topic.

## Configuration

| Variable | Description |
|---|---|
| `SLACK_WEBHOOK_URL` | Comma separated list of Slack webhooks. |

## Permissions

The Lambda labels each finding with the account name from AWS Organizations, which requires `organizations:DescribeAccount`.
When the Lambda doesn't run in the management account, the management account must delegate this permission with an [AWS Organizations resource policy](https://docs.aws.amazon.com/organizations/latest/userguide/orgs_delegate_policies.html).
If the lookup fails, the finding is still posted with the account ID only.

## Development

Tools are managed with [Mise](https://mise.jdx.dev).

```bash
mise install

mise run test
mise run lint
mise run build
```

Releases are published by pushing a `v1.*` tag, which attaches `lambda-handler.zip` to the GitHub release.
