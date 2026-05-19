# Go URL Shortener

URL Shortener service built using **Go (Golang)** and the **GoFiber** web framework. This project is designed following **Clean Architecture** principles to ensure the codebase remains highly testable, maintainable, and scalable.

To optimize redirection speed and minimize primary database load, the system implements the **Cache-Aside Pattern** using **Redis** as an in-memory caching layer in front of a **PostgreSQL** relational database.

## 🚀 Key Features
*   **Clean Architecture**: Clear separation of concerns between Entity, Repository, Service, and Delivery (HTTP Handler) layers.
*   **Base62 Encoding**: Efficient, URL-friendly generation of short codes derived from Auto-Increment IDs.
*   **Cache-Aside Pattern**: Reduces PostgreSQL read stress by caching popular short-to-long URL mappings in Redis.
*   **Containerized Development**: Instant local environment setup for PostgreSQL and Redis using Docker Compose.
*   **Auto Migrations**: Structural database schema management handled automatically by GORM on startup.

---

## 🏗️ Project Structure

```text
.
├── config/             # Database & environment configurations
├── internal/
│   ├── entity/         # Data models / Database table representations
│   ├── repository/     # Data access layer (Postgres & Redis implementations)
│   ├── service/        # Business logic layer (Core application logic & Base62)
│   └── delivery/http/  # HTTP Handlers (Fiber routing & controllers)
├── pkg/utils/          # Utility functions (Base62 encoder/decoder)
├── docker-compose.yml  # Docker container definitions for Postgres & Redis
├── .env.example        # Template for environment configuration
├── .gitignore          # Git ignore rules
├── main.go             # Application entry point
├── go.mod
└── go.sum
```

## 🛠️ Tech Stack & Dependencies
- Language: Go (Golang)
- Web Framework: GoFiber v2
- ORM: GORM
- Database: PostgreSQL 15
- Caching: Redis & go-redis
- Environment Manager: Godotenv

## 🏃 Getting Started
### Prerequisites
- Go installed (v1.21 or higher recommended)
- Docker & Docker Compose installed

### Setup Instructions
1. Clone the Repository

    ``` bash
    git clone https://github.com/yasminadelia/go-url-shortener.git

    cd go-url-shortener
    ```

2. Configure Environment Variables
    \
    Copy the example environment file and adjust credentials if necessary:

    ```bash
    cp .env.example .env
    ```


3. Set up Infrastructure via Docker
    \
    Start the PostgreSQL and Redis containers in detached mode:
   ```
   docker-compose up -d
   ```
   
4. Download Dependencies & Sync

    ```
    go mod tidy
    ```

5. **Run the Application**
   ```
   go run main.go
   ```
   
    The server will start listening on http://localhost:8080.

## 🔌 API Documentation
1. Shorten a URL \
Generates a unique short code for a given long URL.

    * URL: `/api/shorten`

    * Method: POST

    * Headers: Content-Type: application/json

    * Body:
      ```json
      {
        "long_url": "[https://www.google.com/search?q=software+architecture+best+practices](https://www.google.com/search?q=software+architecture+best+practices)"
      }
      ```

    *   Response (201 Created):
        ```json
        {
          "status": 201,
          "message": "Success shorten URL",
          "data": {
            "ID": 1,
            "LongURL": "[https://www.google.com/search?q=software+architecture+best+practices](https://www.google.com/search?q=software+architecture+best+practices)",
            "ShortCode": "1",
            "CreatedAt": "2026-05-19T11:00:00Z"
          }
        }
    
2. URL Redirect\
Redirects the client from the short token to its corresponding original long URL.

    * URL: `/:shortCode`
    * Method: GET
    * Response: HTTP/1.1 302 Found (Automatically redirects the client/browser to the original destination).

## 💡 Architecture & Data Flow Detail
Write Flow (Shortening): POST `/api/shorten` -> Input long URL -> Inserts into PostgreSQL to fetch the unique Auto-Increment ID -> Encodes the numeric ID into a Base62 String (Short Code) -> Updates the row record with the short code in Postgres -> Caches the key-value pair into Redis (with a 24-Hour TTL) -> Returns JSON response.

Read Flow (Redirection): GET `/:shortCode` -> Query Redis cache -> If Cache Hit, immediately execute a 302 redirect -> If Cache Miss, query PostgreSQL -> Repopulate Redis cache with the retrieved data -> Execute 302 redirect to the destination URL.