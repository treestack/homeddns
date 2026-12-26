# Release image: built by GoReleaser (dockers_v2) from the release binaries.
# distroless/static has CA certificates, time zone data and the nonroot user.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

ARG TARGETPLATFORM
COPY ${TARGETPLATFORM}/homeddns /homeddns

USER nonroot:nonroot
EXPOSE 8053
# Exec form: distroless has no shell. Reads PORT and SSL, so set the port
# with PORT rather than "server --port".
HEALTHCHECK --interval=30s --timeout=10s --start-period=10s --retries=3 \
  CMD ["/homeddns", "health"]
ENTRYPOINT ["/homeddns"]
