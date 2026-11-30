# syntax=docker/dockerfile:1

FROM golang:1.26 AS builder

WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN go vet ./... && go test -v -race ./...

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
