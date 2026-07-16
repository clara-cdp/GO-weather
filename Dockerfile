FROM golang:1.24.13-bookworm AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc \
    libgl1-mesa-dev \
    libxcursor-dev \
    libxfixes-dev \
    libxi-dev \
    libxinerama-dev \
    libxkbcommon-dev \
    libxrandr-dev \
    pkg-config \
    xorg-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o /out/go-weather .

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libegl1 \
    libgl1 \
    libgles2 \
    libwayland-client0 \
    libx11-6 \
    libxcursor1 \
    libxext6 \
    libxfixes3 \
    libxi6 \
    libxinerama1 \
    libxkbcommon0 \
    libxrandr2 \
    libxxf86vm1 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /out/go-weather /usr/local/bin/go-weather

ENV DB_PATH=/data/sql.db

RUN mkdir -p /data

VOLUME ["/data"]

CMD ["go-weather"]
