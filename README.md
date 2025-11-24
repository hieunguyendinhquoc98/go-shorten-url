# Go Shorten URL
A minimal URL shortening service implemented in Go with Redis and PostgreSQL support.

## Prerequisites
- **Go**: Go 1.25+.
- **PostgreSQL**: 17+.
- **Redis**: Used for caching slugs, rate limiting decode attempts.

## How to run
1. Set up PostgreSQL and Redis instances.
2. Configure environment variables for database & redis connections & secret keys in config/application.yaml file
3. Run the Go:
   ```bash
   make migrate
   make run
   ```
OR If you have Docker installed, you can run the service using Docker Compose, do not change the config/application.yaml file
   ```bash
      make docker-local
   ```
## Project structure
Follow clean architecture principles:
```
.
├─ cmd/               # Service entrypoints (HTTP server) and migration runner
├─ config/            # Configuration files (YAML) for local and production environments
├─ deployment/        # Dockerfiles for deployment
├─ docs/              # Swagger API documentation
├─ internal/
│  ├─ controller/http/v1/  # Versioned HTTP handlers, request/response models, and http middlewares
│  ├─ entity/              # Domain entities definitions and their common functions (e.g., Link) 
│  ├─ logic/               # Business logic for URL shortening and retrieval
│  └─ repo/                # Adapters for entity to interact with PostgreSQL Server
├─ migrations/        # Database schema migrations for PostgreSQL
├─ pkg/               # Shared utilities used across internal packages
├─ vendor/            # Vendored Go modules (ensures reproducible builds offline)
└─ Makefile           # Common tasks for building, testing, and running the service
```

## Swagger API Documentation
The API documentation is available at `/swagger/index.html` once the service is running.

## Encoding algorithm
The `/encode` endpoint takes a long URL and deterministically returns a short slug:
1. **Lookup or insert**: If the URL already exists, return the previously generated slug; otherwise, fetch the next monotonic sequence from PostgreSQL.
2. **Keyed permutation**: Apply a reversible 64-bit permutation to the sequence using a secret key (`SecretKey`) to make the slug hard to guess while remaining collision-free for the input sequence domain.
3. **Cycle walking**: If the permuted value exceeds the representable range for the configured slug length (`SlugLength`), reapply the permutation until it fits, preserving a one-to-one mapping.
4. **Base62 encoding**: Encode the bounded integer to a fixed-length Base62 string using `0-9`, `a-z`, and `A-Z`.
5. **Persist**: Store the resulting slug and long URL in PostgreSQL and cache the mapping in Redis.

This approach ensures fixed-length slugs, avoids collisions within the allocated sequence space, and obscures the underlying numeric IDs.

## Potential attack vectors and mitigations
- **Slug enumeration or guessing**: Attackers may brute force slugs to find valid targets. Mitigate with strict slug regex validation, canonical base-URL checks, and per-IP rate limiting on decode/redirect paths.
- **Decode spam or replay**: Excessive decode requests from the same IP can exhaust resources. The server counts decode attempts per IP and slug in Redis and returns HTTP 429 when limits are exceeded; optional `Idempotency-Key` headers can reject concurrent duplicate submissions.
- **Cache poisoning**: Tampering with cached slug-to-URL entries could redirect users. Use namespaced Redis keys, short TTLs for derived entries, and rely on PostgreSQL as the source of truth.
- **Input validation issues**: Unvalidated URLs can enable open redirects or SSRF. The service enforces base-URL normalization and slug-pattern checks before processing decode/redirect requests.
- **Data loss or inconsistencies**: If PostgreSQL or Redis is unavailable, encode/decode operations may fail. Deploy health checks, timeouts, and retries where appropriate to keep the system resilient.

## Scaling and collision handling
- **Horizontal scaling**: The service is stateless aside from Redis/PostgreSQL, so multiple HTTP replicas can run behind a load balancer. Shared Redis handles rate limits and caches; PostgreSQL manages durable storage and sequencing.
- **Sequence generation**: PostgreSQL supplies a monotonic sequence for slug creation. Because the permutation is bijective within the configured Base62 space, collisions do not occur as long as the sequence value stays below `62^SlugLength`.
- **Slug space expansion**: If traffic approaches the slug-space limit, increase `SlugLength` (and deploy a new secret key if needed) to enlarge the addressable space; existing slugs remain valid because they were previously persisted.
- **Read performance**: Add read replicas for PostgreSQL, tune Redis caching for hot slugs, and consider CDN caching for redirect responses to reduce origin load.
- **Resilience**: Use connection pooling, request timeouts, and circuit breakers to keep API nodes responsive during partial outages.
