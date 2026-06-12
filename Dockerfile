# Stage 1: Build the simulator binary
FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /k8s-exam-simulator .

# Stage 2: Minimal runtime image with kubectl
FROM alpine:3.21

ARG KUBECTL_VERSION=v1.31.0
ARG TARGETARCH=amd64

RUN apk add --no-cache ca-certificates curl bash

# Install kubectl
RUN curl -fsSL "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/${TARGETARCH}/kubectl" \
      -o /usr/local/bin/kubectl && \
    chmod +x /usr/local/bin/kubectl

# Copy the simulator binary
COPY --from=builder /k8s-exam-simulator /usr/local/bin/k8s-exam-simulator

# Copy question bank
COPY questions /app/questions

WORKDIR /app

ENTRYPOINT ["k8s-exam-simulator"]
