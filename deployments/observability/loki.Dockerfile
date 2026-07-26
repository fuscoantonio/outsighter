FROM grafana/loki:3.7.4
COPY --from=busybox:musl /bin/busybox /bin/busybox
