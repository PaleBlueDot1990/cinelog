# 🎬 CineLog — Personal Movie Diary

A personal movie diary application powered by TMDB. Search, discover, log, rate, and review every film you watch.

## Features

- 🔍 **Search** movies from TMDB's entire library
- 📝 **Diary** — Log every movie you watch with date, rating, and review
- 🔖 **Watchlist** — Keep track of movies you want to watch
- 📋 **Custom Lists** — Organize movies into collections
- 📊 **Statistics** — View your watching habits and rating trends
- 🌙 **Dark cinematic UI** with smooth animations

## Getting Started

### Prerequisites

- [Go 1.22+](https://go.dev/dl/)
- A free TMDB API key

### Get Your TMDB API Key

1. Create a free account at [themoviedb.org/signup](https://www.themoviedb.org/signup)
2. Verify your email
3. Go to **Settings → API** (or visit [themoviedb.org/settings/api](https://www.themoviedb.org/settings/api))
4. Click **"Request an API Key"** → select **Developer**
5. Fill in the application form (any details work for personal use)
6. Copy the **"API Read Access Token"** (the long one, NOT the short API Key)

### Setup

```bash
# Clone or navigate to the project
cd cinelog

# Copy the environment template
cp .env.example .env

# Edit .env and paste your TMDB token and a JWT secret
# TMDB_API_TOKEN=your_token_here
# JWT_SECRET=$(openssl rand -hex 32)

# Install dependencies
make deps

# Run the server
make run
```

The app will be available at **http://localhost:8080**

### First Time Usage

1. Open http://localhost:8080
2. Create an account (click "Create one" on the login page)
3. Start searching and logging movies!

## Project Structure

```
cinelog/
├── main.go                  # Entry point
├── internal/
│   ├── config/              # Environment config loader
│   ├── database/            # SQLite + GORM setup
│   ├── models/              # Data models
│   ├── repository/          # Database operations
│   ├── service/             # Business logic
│   ├── handler/             # HTTP handlers
│   ├── middleware/           # JWT auth middleware
│   ├── tmdb/                # TMDB API client
│   └── router/              # Chi router setup
└── web/                     # Frontend (HTML/CSS/JS)
```

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Backend   | Go, Chi router |
| Database  | SQLite (GORM) |
| Auth      | JWT (bcrypt) |
| API       | TMDB v3 |
| Frontend  | Vanilla HTML/CSS/JS |

## Make Commands

```bash
make run            # Start dev server
make build          # Build binary
make test           # Run tests
make test-coverage  # Tests with coverage report
make clean          # Remove build artifacts
make deps           # Install/tidy dependencies
```
