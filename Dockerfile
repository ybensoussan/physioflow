FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o physio .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/physio .
COPY static/ ./static/
RUN mkdir -p /app/data /app/uploads
ENV DB_PATH=/app/data/physio.db
ENV UPLOADS_DIR=/app/uploads
EXPOSE 8080
CMD ["./physio"]
