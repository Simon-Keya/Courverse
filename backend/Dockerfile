FROM golang:1.24-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod ./
RUN go mod download && go mod verify
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/courverse-api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/bootstrap-admin ./cmd/bootstrap-admin && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/courverse-worker ./cmd/worker
FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.title="Courverse API" \
      org.opencontainers.image.description="Courverse modular-monolith API runtime"
WORKDIR /app
COPY --from=build /out/courverse-api /app/courverse-api
COPY --from=build /out/bootstrap-admin /app/bootstrap-admin
COPY --from=build /out/courverse-worker /app/courverse-worker
EXPOSE 8080
USER nonroot:nonroot
ENV HEALTHCHECK_URL=http://127.0.0.1:8080/health/ready
HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 CMD ["/app/courverse-api", "healthcheck"]
ENTRYPOINT ["/app/courverse-api"]
