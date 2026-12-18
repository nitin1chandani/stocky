FROM golang:1.25-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /stocky ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /stocky /stocky

ENV GIN_MODE=release

EXPOSE 8080

ENTRYPOINT ["/stocky"]
