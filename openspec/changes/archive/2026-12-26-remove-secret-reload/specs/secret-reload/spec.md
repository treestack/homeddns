## REMOVED Requirements

### Requirement: Watched settings
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Reload interval
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Change detection by content
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Changes settle
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Credentials replaced together
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Running requests finish
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Bad new values keep the old ones
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Reload makes no DNS call
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Reloads logged without secrets
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Other state survives
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.

### Requirement: Shutdown order
**Reason**: Secret files are applied by a restart; HomeDDNS starts quickly and handles a few requests per hour, so runtime reloading is not worth its complexity.
**Migration**: Restart HomeDDNS after rotating a secret file (on Kubernetes `kubectl rollout restart deployment/homeddns`, or a controller such as Reloader). Remove `SECRET_RELOAD_INTERVAL`.
