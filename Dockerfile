# ---------- 1. Build the binary ----------
FROM golang:1.27-alpine AS build

WORKDIR /src

# Dependencies first: Docker reuses this layer until go.mod or go.sum changes.
COPY go.mod go.sum ./
RUN go mod download

# The code. A new top-level folder needs its own COPY line here.
COPY main.go ./
COPY api ./api
COPY apps ./apps

# CGO_ENABLED=0   one static binary, no C libraries needed
# -trimpath       no local file paths inside the binary
# -s -w           no debug info, so the binary is smaller
RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /m-sync-api \
    .


# ---------- 2. Run it: a small image with only the binary ----------
FROM alpine:3

COPY --from=build /m-sync-api /usr/local/bin/m-sync-api

ENTRYPOINT ["m-sync-api"]
