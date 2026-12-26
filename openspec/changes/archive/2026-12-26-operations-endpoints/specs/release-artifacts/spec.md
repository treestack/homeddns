## ADDED Requirements

### Requirement: Container health check
The release container image SHALL declare a Docker health check that runs `homeddns health`. The Home Assistant add-on image needs none.

#### Scenario: Docker reports health
- **WHEN** a user runs the release image with valid settings and the server has started
- **THEN** `docker ps` shows the container as healthy
