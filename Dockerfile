FROM golang:1.20-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o app .

FROM rust:1.72 AS runtime
RUN rustup target add wasm32-unknown-unknown \
  && rustup component add rustfmt \
  && curl -fsSL -o /usr/local/bin/sccache https://github.com/mozilla/sccache/releases/download/v0.4.1/sccache-v0.4.1-x86_64-unknown-linux-musl.tar.gz \
  && tar -xzf /usr/local/bin/sccache -C /usr/local/bin --strip-components=1 sccache-v0.4.1-x86_64-unknown-linux-musl/sccache \
  && rm -f /usr/local/bin/sccache \
  && chmod +x /usr/local/bin/sccache
ENV RUSTC_WRAPPER=/usr/local/bin/sccache
ENV SCCACHE_DIR=/tmp/sccache
WORKDIR /app
COPY --from=builder /app/app .
EXPOSE 3001
CMD ["./app"]
