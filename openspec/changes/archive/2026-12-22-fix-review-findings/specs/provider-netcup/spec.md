# Spec Delta

## MODIFIED Requirements

### Requirement: Shared API session
The provider SHALL log in once and reuse the API session for subsequent calls. A session unused for more than 10 minutes SHALL be replaced by a new login before its next use. Concurrent requests SHALL NOT cause more than one login at a time. A request waiting for another request's use of the session SHALL stop waiting when its time limit runs out and fail with a timeout error.

#### Scenario: Session reused
- **WHEN** two updates are processed 2 minutes apart
- **THEN** only one login is sent to the API

#### Scenario: Idle session replaced
- **WHEN** an update arrives 11 minutes after the last API call
- **THEN** the provider logs in again before sending the update

#### Scenario: Concurrent first use
- **WHEN** two updates arrive at the same time and no session exists
- **THEN** exactly one login is sent

#### Scenario: Waiting past the time limit
- **WHEN** an update waits for the session while another update's API call is stuck, and its 30-second limit runs out
- **THEN** it stops waiting, sends nothing and answers `911` within the limit
