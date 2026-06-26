# --- Server image ---
FROM alpine:3.20 AS server
RUN apk --no-cache add ca-certificates
COPY bin/server /usr/local/bin/server
ENTRYPOINT ["server"]

# --- Publisher image ---
FROM alpine:3.20 AS publisher
RUN apk --no-cache add ca-certificates
COPY bin/publisher /usr/local/bin/publisher
ENTRYPOINT ["publisher"]

# --- Worker image ---
FROM alpine:3.20 AS worker
RUN apk --no-cache add ca-certificates
COPY bin/worker /usr/local/bin/worker
ENTRYPOINT ["worker"]
