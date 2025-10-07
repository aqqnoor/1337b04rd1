# 1337b04rd 📂

![Go](https://img.shields.io/badge/Go-1.23-blue) ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-blue) ![Docker](https://img.shields.io/badge/Docker-✓-blue)

An anonymous image board backend written in **Go**. Supports threads, comments, image uploads to S3-compatible storage (MinIO), and session tracking via cookies. Built using **Hexagonal Architecture**, follows clean coding principles, and includes a frontend with Go templates.

## ✨ Features

- 🛸 Anonymous sessions with Rick & Morty avatars
- 📍 Thread and comment posting
- 📷 Image upload support (MinIO / S3-compatible)
- ⌛ Auto-cleanup of threads without comments
- ⚖️ Moderation-ready architecture
- ✨ Clean Go codebase with layered separation


## 📚 Tech Stack

- **Go** 1.23+
- **PostgreSQL**
- **MinIO** (S3-compatible object storage)
- **HTML templates** (server-rendered)
- **Docker** (virtualization)

## 🧬 Project Structure

```
├── 1337b04rd
├── cmd
│   └── 1337b04rd
│       └── main.go
├── docker-compose.yml
├── Dockerfile
├── ERD.png
├── go.mod
├── go.sum
├── helper
│   └── helper.go
├── init.sql
├── internal
│   ├── adapters
│   │   ├── http
│   │   │   ├── handlers/
│   │   │   └── templates/
│   │   │       └── static
│   │   │           ├── blanket.jpg
│   │   │           ├── empty.png
│   │   │           ├── icons/
│   │   │           └── styles.css
│   │   ├── middleware
│   │   │   └── sessionMeddleware.go
│   │   ├── repositories
│   │   │   ├── cache/
│   │   │   └── postgres/
│   │   └── storage
│   │       └── s3_storage.go
│   ├── config/
│   └── core
│       ├── domain/
│       ├── ports/
│       └── services/
├── policy
│   └── public-upload.json
├── post.html
└── README.md
```

## ╰┈➤ Getting Started (Local)

### 1. Clone & Init

```bash
git clone git@git.platform.alem.school:asarmukh/1337b04rd.git
cd 1337b04rd
```

### 2. Setup `.env`

Create `.env` based on `.env.example`:

```env
# App settings
PORT=8080

# Database settings
DB_HOST=db
DB_USER=hackerboard
DB_PASSWORD=hackerboard
DB_NAME=leet_board
DB_PORT=5432

# Minio S3 settings
S3_ENDPOINT=minio:9000
S3_ACCESS_KEY=minioadmin
S3_SECRET_KEY=minioadmin
S3_BUCKET_THREADS=threads
S3_BUCKET_COMMENTS=comments
S3_BUCKET_POSTS=posts  
```

### 3. Run MinIO

Use:
```bash
docker-compose up --build
```

Then open:
```
http://localhost:'port'
```

## 👨🏻‍💻 Authors

- [![Status](https://img.shields.io/badge/alem-asarmukh-success?logo=github)](https://platform.alem.school/git/asarmukh)
- [![Status](https://img.shields.io/badge/alem-aorazbai-success?logo=github)](https://platform.alem.school/git/aorazbai)
