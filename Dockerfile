FROM golang:1.21-alpine

WORKDIR /app
COPY . .

# สร้าง go.mod ชั่วคราว ถ้ายังไม่มี
RUN go mod init proxy || true

RUN go build -o proxy .

EXPOSE 8080 8081
CMD ["./proxy"]
