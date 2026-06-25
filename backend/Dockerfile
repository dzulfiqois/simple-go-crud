FROM golang:alpine AS builder
WORKDIR /app

# Salin semua file dari folder backend lokal ke Docker terlebih dahulu
COPY . .

# Jalankan instalasi driver secara eksplisit dengan flag global proxy aktif
# ENV GOPROXY=https://proxy.golang.org,direct
RUN go get github.com/lib/pq
RUN go mod tidy
RUN go mod download

# Build aplikasi
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# ---- STAGE RUNNER ----
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]