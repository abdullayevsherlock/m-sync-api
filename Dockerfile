FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY api ./api
COPY apps ./apps
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /m-sync-api .

FROM alpine:3
COPY --from=build /m-sync-api /usr/local/bin/m-sync-api
ENTRYPOINT ["m-sync-api"]
