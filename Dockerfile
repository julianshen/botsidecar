# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" -o /out/botsidecar ./cmd/botsidecar

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/botsidecar /botsidecar
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/botsidecar"]
