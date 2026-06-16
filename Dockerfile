FROM golang:1.26-alpine AS build

WORKDIR /src
RUN apk add --no-cache ca-certificates

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/jobparser ./cmd/jobparser

FROM alpine:3.22

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY --from=build /out/jobparser /usr/local/bin/jobparser
COPY migrations ./migrations
COPY config.example.yaml ./config.yaml

USER nobody

ENTRYPOINT ["jobparser"]
CMD ["serve", "-config", "/app/config.yaml"]

