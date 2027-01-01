# The image has one static program, no shell and no package manager. Production does not use it: there the program
# works under systemd, see docs/deploy.md. It is for a start without Go: docker compose --profile app up --build
FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /app ./cmd/app

FROM scratch
# Calls to other services need the list of trusted certificates.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /app /app
USER 65532:65532
# In a container the service must listen on all addresses, the published port decides who can reach it.
ENV HTTP_LISTEN_ADDRESS=0.0.0.0:7272
EXPOSE 7272
ENTRYPOINT ["/app"]
