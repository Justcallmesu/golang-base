FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags "-X main.Version=1.0.0" -o /out/server ./cmd/server 


# RUNNER
FROM alpine:3.23

RUN adduser -D appuser
USER appuser
COPY --from=build /out/server /app/server

EXPOSE 8080
ENTRYPOINT [ "/app/server" ]