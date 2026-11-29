# syntax=docker/dockerfile:1

FROM golang:latest AS builder

WORKDIR /src
COPY . .

ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/vanitygo ./cmd/vanitygo

FROM scratch

COPY --from=builder /out/vanitygo /vanitygo

USER 65532:65532
EXPOSE 8090
VOLUME ["/etc/vanitygo"]

ENTRYPOINT ["/vanitygo"]
CMD ["-config", "/etc/vanitygo/config.json", "-listen", ":8090"]
