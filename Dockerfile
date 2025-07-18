FROM alpine:latest
COPY k8s-supervisord /usr/local/bin/k8s-supervisord
ENTRYPOINT [ "/usr/local/bin/k8s-supervisord" ]