FROM golang:1.25-bookworm AS builder

WORKDIR /build

# Install ONNX Runtime C library (needed for CGo build)
RUN apt-get update && apt-get install -y wget && \
    wget -q https://github.com/microsoft/onnxruntime/releases/download/v1.26.0/onnxruntime-linux-x64-1.26.0.tgz && \
    tar -xzf onnxruntime-linux-x64-1.26.0.tgz && \
    cp onnxruntime-linux-x64-1.26.0/lib/libonnxruntime* /usr/lib/ && \
    cp -r onnxruntime-linux-x64-1.26.0/include/* /usr/local/include/ && \
    ldconfig && \
    rm -rf onnxruntime-linux-x64-1.26.0*

# Download embedding model
RUN mkdir -p /build/models/all-MiniLM-L6-v2 && \
    wget -q https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main/vocab.txt \
      -O /build/models/all-MiniLM-L6-v2/vocab.txt && \
    wget -q https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/main/onnx/model.onnx \
      -O /build/models/all-MiniLM-L6-v2/model.onnx

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 go build -o server .

# ---- Runtime stage ----
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y wget && \
    wget -q https://github.com/microsoft/onnxruntime/releases/download/v1.26.0/onnxruntime-linux-x64-1.26.0.tgz && \
    tar -xzf onnxruntime-linux-x64-1.26.0.tgz && \
    cp onnxruntime-linux-x64-1.26.0/lib/libonnxruntime* /usr/lib/ && \
    ldconfig && \
    rm -rf onnxruntime-linux-x64-1.26.0* && \
    apt-get remove -y wget && apt-get autoremove -y && \
    rm -rf /var/lib/apt/lists/*

COPY --from=builder /build/server /app/server
COPY --from=builder /build/models /app/models

ENV EMBEDDING_MODE=local
ENV EMBEDDING_MODEL_PATH=/app/models/all-MiniLM-L6-v2

EXPOSE 8080

CMD ["/app/server"]
