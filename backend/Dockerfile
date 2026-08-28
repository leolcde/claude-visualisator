FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Runs as root so it can read host-owned config files (e.g. settings.json is
# mode 600). All Claude mounts are read-only, and nothing is ever written.
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/server /server
EXPOSE 7777
ENTRYPOINT ["/server"]
CMD ["--addr", "0.0.0.0:7777", "--claude-dir", "/claude", "--claude-json", "/claude.json", "--project-dir", "/project"]
