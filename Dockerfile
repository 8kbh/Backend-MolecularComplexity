FROM golang:1.25.3-alpine AS builder

WORKDIR /app/file-cleaner
COPY file-cleaner/go.mod file-cleaner/go.sum ./
COPY file-cleaner/ ./
RUN go build -o file-cleaner

WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN go build -o corr-finder

FROM ubuntu:latest
RUN apt-get update
RUN apt-get install -y wget libexpat1 libxtst6 libxrender1

WORKDIR /app/backend-add-mc
RUN wget -qO- https://astral.sh/uv/install.sh -O install_uv.sh
RUN INCUBATOR_VER=1 sh install_uv.sh
COPY backend-add-mc/pyproject.toml ./
RUN /root/.local/bin/uv sync && /root/.local/bin/uv cache clean
COPY backend-add-mc/ ./

WORKDIR /app

RUN mkdir ./temp

COPY --from=builder /app/file-cleaner/file-cleaner .
COPY --from=builder /app/backend/corr-finder .

CMD sh -c "cd /app && ./file-cleaner -dir ./temp -delay 60 & ./corr-finder & (cd ./backend-add-mc && /root/.local/bin/uv run server.py)"

EXPOSE 8080 5000
