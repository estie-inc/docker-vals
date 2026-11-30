FROM golang:1.27-alpine AS deps

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY cmd/ cmd/

FROM deps AS test
RUN CGO_ENABLED=0 go test -v ./...

FROM deps AS builder
ARG GOOS=darwin
ARG GOARCH=arm64
RUN CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} \
    go build -ldflags="-s -w" -trimpath -o /docker-vals ./cmd/docker-vals

FROM scratch AS export
COPY --from=builder /docker-vals /docker-vals
