# 🔌 Redis TCP Proxy + HTTP Health API (Golang)

โปรเจกต์นี้คือ lightweight TCP proxy เขียนด้วย Go สำหรับ Redis ที่รับคำสั่งผ่านพอร์ต `8080` แล้ว forward ไปยัง Redis server ที่พอร์ต `6379` พร้อมมี HTTP endpoint `/alive` ที่พอร์ต `8081` สำหรับ health check

---

## ✨ Features

- 🌀 TCP Proxy (Transparent Forwarder)
- 🩺 HTTP Health API (`/alive`)
- 🐳 Dockerized (Compose-ready)
- ⚡ Lightweight & fast (ใช้ Go + net/io)

---

## 🛠 วิธีใช้งาน

### 1. Clone และรัน

```bash
git clone https://github.com/<your-username>/redis-tcp-proxy.git
cd redis-tcp-proxy
docker-compose up --build -d
```

### 2. ทดสอบ Redis ผ่าน Proxy

```bash
# ใช้ redis-cli ผ่าน docker
docker run -it --rm --network host redis redis-cli -h 127.0.0.1 -p 8080 ping
# => PONG
```

### 3. ทดสอบ HTTP API

```bash
curl http://localhost:8081/alive
# => OK
```

---

## 💻 ใช้กับ .NET (StackExchange.Redis)

```bash
dotnet add package StackExchange.Redis
```

```csharp
using StackExchange.Redis;

var redis = await ConnectionMultiplexer.ConnectAsync("localhost:8080");

var db = redis.GetDatabase();
await db.StringSetAsync("hello", "world");

Console.WriteLine(await db.StringGetAsync("hello")); // => world
```

---

## 🔗 Ports

| Port | Description         |
|------|---------------------|
| 8080 | TCP Proxy to Redis  |
| 8081 | HTTP Health API     |
| 6379 | Redis (ภายใน container) |

---

## 📁 โครงสร้างโปรเจกต์

```
.
├── Dockerfile           # Build proxy service
├── docker-compose.yml   # Compose Redis + Proxy
├── main.go              # TCP proxy + HTTP health API
├── README.md            # This file
```
