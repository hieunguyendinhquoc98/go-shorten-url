# Go Shorten URL
A minimal URL shortening service implemented in Go using Redis and PostgreSQL.

## 1. Prerequisites
- **Go**: Go 1.25+.
- **PostgreSQL**: 17+.
- **Redis**: Used for caching slugs, rate limiting decode attempts.
- **Make**: version 4.0+.
- **Docker** (optional): For running the service in a containerized environment.

## 2. How to run
1. Set up PostgreSQL and Redis instances.
2. Configure environment variables for database & redis connections & secret keys in config/application.yaml file
3. Run the Go:
   ```bash
   make install
   make tidy
   make migrate
   make run
   ```
### **OR**
If you have Docker installed, you can run the service using Docker Compose, do not need to change the config/application.yaml file
   ```bash
      make docker-local
   ```