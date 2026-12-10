FROM golang:1.27.5-bookworm AS build

WORKDIR /src
ENV CGO_ENABLED=0 GOVCS=*:off GOPROXY=https://proxy.golang.org GOFLAGS=-buildvcs=false

COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN go build -o /out/looplog .

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=build /out/looplog /usr/local/bin/looplog
COPY public/ public/
RUN mkdir -p storage && chown 65532:65532 storage

USER 65532:65532
ENTRYPOINT ["looplog"]
CMD ["serve", "--host=0.0.0.0", "--port=8000"]
