# Process supervisor

A lightweight process supervisor for Kubernetes environments, written in Go. This tool provides supervisord-like functionality for managing and monitoring multiple processes within containers, with built-in support for graceful shutdowns, retry logic, and configurable execution intervals.

## Features

- 🔄 **Process Management**: Run and monitor multiple processes/threads concurrently
- ⚙️ **Configurable Retry Logic**: Automatic restart with exponential backoff on failures
- 🕐 **Flexible Scheduling**: Configurable execution intervals and timeouts
- 🛡️ **Graceful Shutdown**: Proper signal handling and graceful process termination
- 📊 **Structured Logging**: JSON logging for Kubernetes environments, text logging for local development
- 🐳 **Container Ready**: Optimized for containerized deployments
- 📝 **YAML Configuration**: Easy configuration management through YAML files
- 🌐 **Web Interface**: Built-in web server for monitoring (optional)

## Usage

### Dockerfile

```dockerfile
FROM your-base-image

COPY --from=paskalmaksim/k8s-supervisord:dev /usr/local/bin/k8s-supervisord /usr/local/bin/k8s-supervisord
```

### Run in kubernetes
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: test-app
  labels:
    app: test-app
spec:
  securityContext:
    runAsUser: 1000
  containers:
  - name: test-app
    image: your-base-image-with-app:latest
    command:
    - k8s-supervisord
    - --verbose
    - --
    - echo
    - "Excecuting subprocesses with supervisord"
    ports:
    - containerPort: 8080
      name: http
    readinessProbe: # <- kubernetes will check if subprocess is active
      httpGet:
        path: /ready
        port: http
    livenessProbe: # <- kubernetes will restart supervisord if it freezed
      initialDelaySeconds: 30
      httpGet:
        path: /healthz
        port: http
```