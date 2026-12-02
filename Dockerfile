FROM golang:1.27 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY api ./api
COPY cmd ./cmd
COPY docs ./docs
COPY internal ./internal
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /out/secret-santa ./cmd

FROM alpine:3.20
RUN adduser -D -H appuser
COPY --from=build /out/secret-santa /secret-santa
COPY --chmod=0444 config.yaml /config.yaml

EXPOSE 8080
USER appuser
ENTRYPOINT ["/secret-santa", "-config", "/config.yaml"]
