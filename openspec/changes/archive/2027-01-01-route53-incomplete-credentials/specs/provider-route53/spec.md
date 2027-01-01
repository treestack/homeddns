# Spec Delta

## MODIFIED Requirements

### Requirement: Credentials
The provider SHALL use the standard AWS credential chain. When `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` are available from the settings lookup, they SHALL be used as static credentials, with `AWS_SESSION_TOKEN` if set. When exactly one of the two is available, startup SHALL fail with an error naming the missing setting and its `_FILE` variant, instead of falling back to the chain. `AWS_REGION` from the settings lookup SHALL be used if set.

#### Scenario: Keys from the Home Assistant options
- **WHEN** `aws_access_key_id` and `aws_secret_access_key` are only set in the Home Assistant options file
- **THEN** the provider signs its requests with those keys

#### Scenario: IRSA in Kubernetes
- **WHEN** no access keys are set and the pod has a web identity token for an IAM role
- **THEN** the provider uses that role's credentials

#### Scenario: Only the access key ID is set
- **WHEN** `AWS_ACCESS_KEY_ID` is set and neither `AWS_SECRET_ACCESS_KEY` nor `AWS_SECRET_ACCESS_KEY_FILE` is
- **THEN** the server does not start and the error names `AWS_SECRET_ACCESS_KEY`

#### Scenario: Only the secret key is set
- **WHEN** `AWS_SECRET_ACCESS_KEY` is set and neither `AWS_ACCESS_KEY_ID` nor `AWS_ACCESS_KEY_ID_FILE` is
- **THEN** the server does not start and the error names `AWS_ACCESS_KEY_ID`
