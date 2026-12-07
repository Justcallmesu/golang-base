FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.Version=1.0.0" -o /out/server ./cmd/server \
    && CGO_ENABLED=0 go build -ldflags "-s -w" -o /out/migrations ./cmd/migrations \
    && CGO_ENABLED=0 go build -ldflags "-s -w" -o /out/seeder ./cmd/seeder


# RUNNER
FROM alpine:3.23

RUN adduser -D appuser
USER appuser
COPY --from=build /out/ /app/

EXPOSE 8080
CMD ["/app/server"]