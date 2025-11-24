## Project structure
Follow clean architecture principles:
```
.
├─ cmd/               # Main application entrypoints
├─ config/            # Configuration for local and production environments
├─ deployment/        # Dockerfiles for deployment
├─ docs/              # Swagger API documentation
├─ internal/
│  ├─ controller/http/v1/  # Versioned HTTP handlers, request/response models, and http middlewares
│  ├─ entity/              # Domain entities definitions and their common functions (e.g.: Link) 
│  ├─ logic/               # Business logic for URL shortening and retrieval
│  └─ repo/                # Adapters for entity to interact with PostgreSQL Server
├─ migrations/        # Database schema migrations for PostgreSQL
├─ pkg/               # Shared utilities used across internal packages
├─ vendor/            # Vendored Go modules to ensures reproducible builds offline
└─ Makefile           # Common tasks for building, testing, and running the service
```

## Encoding algorithm
The slug generation algorithm guarantees: (1) fixed length, (2) collision-free within the allocated space, (3) sequence obfuscation (hard to infer insertion order), (4) O(1) performance.

Detailed steps:
1. Fetch the next monotonic value from PostgreSQL: `nextval('link_seq')` → `seq`. This is globally unique over time.
2. Apply a keyed 64‑bit permutation: `y = obfuscate64(seq, SecretKey)`.
   - Purpose: transforms the sequential number into something that appears random.
   - Implementation idea: XOR with secret key, multiply by an odd 64‑bit constant, then rotate bits. This yields a bijection over the 64‑bit space.
3. Cycle walking: while `y >= 62^SlugLength` (outside the representable slug space), re‑apply the permutation: `y = obfuscate64(y, SecretKey)`. This preserves bijectivity without using modulo (which could skew distribution near boundaries).
4. Convert `y` to fixed‑length Base62:
   - Alphabet: `0-9 a-z A-Z` (62 symbols).
   - Fill from right to left: `char[i] = alphabet[y % 62]`, then `y /= 62`.
5. Persist to PostgreSQL: `INSERT ... ON CONFLICT(url) DO NOTHING` so repeated requests for the same URL return the existing slug (idempotent).
6. Cache `id -> original_url` in Redis with a short TTL to accelerate subsequent decode/redirect operations.

Properties:
- Collision free: monotonic sequence + 1‑1 permutation + cycle walking confinement.
- O(1): constant number of permutation + Base62 conversion steps (cycle walking rarely loops more than a few times if space is sized appropriately).
- Hard to guess order: slugs do not reflect underlying sequence position due to permutation.
- Extensible: increase `SlugLength` to expand space (`62^L`) without breaking previously issued slugs.

Minimal pseudo‑code:
```
seq = nextval('link_seq')
M   = 62^SlugLength
y   = permute(seq, SecretKey)
while y >= M {
    y = permute(y, SecretKey) // cycle walk to stay inside space
}
slug = base62Fixed(y, SlugLength)
```
Where:
- `permute` corresponds to `obfuscate64`.
- `base62Fixed` produces exactly `SlugLength` characters because `y < 62^SlugLength` is guaranteed.

Why NOT use a truncated hash (SHA256, etc.):
- Truncation raises collision probability unless you add extra lookup/repair logic.
- Hash output does not naturally fit a controlled numerical space—needs rejection or mapping.
- One‑way only: cannot (even internally) reverse if diagnostic analysis is needed; a permutation can be inverted if ever required.

Edge cases handled:
- URL already exists: return existing slug (idempotency).
- Sequence value theoretically exceeding slug space: cycle walking remaps it inside valid range while maintaining bijectivity.
- SecretKey rotation: new slugs differ; old ones remain valid since they are stored.

## Potential attack vectors and mitigations
This service shortens arbitrary user‑supplied URLs; that surface area invites multiple abuse and security scenarios. Below are the primary attack vectors, their impact, and recommended mitigations.

### 1. Slug Enumeration / Brute Force
**Description:** Automated scanning of the Base62 slug space to discover private or unlinked URLs.
**Impact:** Leakage of internal / sensitive links.
**Mitigations:**
- Rate limit decode/redirect by IP (already using Redis limiter).
- Uniform 404 responses (no distinction between non‑existent vs unauthorized).
- Increase `SlugLength` before space becomes cheap to brute force.
- Anomaly detection on high miss ratio traffic (metrics + alerts).
**Extra techniques:** Implement adaptive rate limiting (token bucket + exponential backoff after repeated misses), and aggregate miss ratio per IP over rolling window (e.g. Redis sorted set).
**Instrumentation:** Counter: `decode_requests_total{status}`; Gauge: `decode_miss_ratio{ip}`; Alert when miss ratio > 0.98 with > N requests/min.
**References:**
- OWASP API Security Top 10 – API4: Excessive Data Exposure (https://owasp.org/API-Security/) 
- Token Bucket vs Leaky Bucket explanation (Cloudflare blog): https://www.cloudflare.com/learning/ddos/glossary/token-bucket/

### 2. Open Redirect Abuse
**Description:** Use trusted domain short links to redirect users to malicious destinations.
**Impact:** Phishing, brand reputation damage.
**Mitigations:**
- Validate scheme (allow only http/https).
- Optional domain allow/deny lists.
- Optional interstitial preview page for untrusted targets.
**Extra techniques:** Enforce allowlist for internal admin usage; optionally sign outbound redirects with HMAC if user consent page required.
**References:**
- OWASP Unvalidated Redirects Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html
- RFC 3986 (URI syntax): https://www.rfc-editor.org/rfc/rfc3986

### 3. Phishing via Mass Link Creation
**Description:** Bulk creation of slugs all pointing to a phishing site.
**Impact:** User compromise, spam.
**Mitigations:**
- Rate limit encode by IP.
- Detect high encode velocity per domain / per IP.
- Takedown workflow (admin flag to disable a slug range or domain).
**Extra techniques:** Maintain domain reputation store; flag domains with high creation velocity or previously reported (store in Redis hash). Add manual review workflow.
**References:**
- OWASP Phishing guidance: https://owasp.org/www-community/attacks/Phishing

### 4. Cache Poisoning (Redis)
**Description:** Insertion of incorrect slug→URL mappings in cache.
**Impact:** Forced redirection to attacker pages.
**Mitigations:**
- Namespaced keys `sl:id:<slug>`; do not expose cache mutation to clients.
- Short TTL; authoritative source is PostgreSQL.
- Least‑privilege Redis credentials (no CONFIG/FLUSHALL).
**Extra techniques:** Use Redis ACLs (Redis 6+) with read/write separation; enable `protected-mode yes`; avoid wildcard keys scans.
**References:**
- Redis Security Model: https://redis.io/docs/latest/operate/oss_and_stack/management/security/
- OWASP Cache Poisoning notes: https://owasp.org/www-community/attacks/Cache_Poisoning

### 5. Rate Limit Bypass / Decode Flood
**Description:** High volume hits to decode or redirect endpoints to exhaust resources.
**Impact:** Elevated latency, possible outage.
**Mitigations:**
- Token bucket / sliding window (present).
- 429 with `Retry-After` header.
- Block or throttle abusive IPs (dynamic deny list).
**Extra techniques:** Layered throttling: per-IP + per-subnet + global concurrency semaphore; apply surge queue (bounded) then shed.
**References:**
- OWASP Denial of Service: https://owasp.org/www-community/attacks/Denial_of_Service
- Netflix concurrency limiting concepts: https://github.com/Netflix/concurrency-limits

### 6. General DoS / Resource Exhaustion
**Description:** CPU, memory, or DB saturation by crafted traffic patterns.
**Impact:** Degraded availability.
**Mitigations:**
- Bounded DB / Redis timeouts; connection pool size caps.
- Circuit breaker or shed load on persistent backend latency spikes.
- Concurrent request limits at reverse proxy.
**Extra techniques:** Use circuit breaker (e.g., fail-fast after latency SLO breach), implement `max_body_size` at reverse proxy, and add CPU & memory cgroups limits in container runtime.
**References:**
- OWASP Performance Considerations: https://cheatsheetseries.owasp.org/cheatsheets/Performance_Cheat_Sheet.html
- Kubernetes Pod Resource Limits: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/

### 7. Race Conditions During Encode
**Description:** Two simultaneous encode requests for the same URL.
**Impact:** Duplicate work, potential inconsistent state.
**Mitigations:**
- `ON CONFLICT(url) DO NOTHING` then re‑read (already implemented).
- Optional per‑URL lightweight lock (Redis SETNX) under extreme contention.
**Extra techniques:** Optional Redis distributed lock: `SET lock:url:<sha256(url)> val NX PX=500` to serialize hot URL creation.
**References:**
- Redis SETNX locking pattern: https://redis.io/docs/latest/develop/use/patterns/distributed-locks/

### 8. Secret Key Leakage / Poor Rotation
**Description:** Exposure of permutation key enables order inference.
**Impact:** Attackers approximate creation chronology.
**Mitigations:**
- Store key only in environment / secret manager.
- Rotate forward only; old slugs remain valid (do not recompute).
- Avoid logging the key or raw obfuscation intermediates.
**Extra techniques:** Use Secret Manager (AWS Secrets Manager / HashiCorp Vault) with automatic rotation; store key version so future slugs tagged implicitly by version (internal only).
**References:**
- HashiCorp Vault: https://developer.hashicorp.com/vault
- OWASP Cryptographic Storage Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html

### 9. SSRF (Server‑Side Request Forgery) via Encoded Internal URLs
**Description:** Users encode internal service endpoints expecting others to indirectly access.
**Impact:** Internal network exposure.
**Mitigations:**
- Reject private / loopback / link‑local IP ranges after DNS resolution.
- Enforce scheme whitelist.
- Optional: asynchronous reputation scanner (no server‑side fetch by default).
**Extra techniques:** After parsing URL, resolve hostname, re-resolve (double DNS) to block DNS rebinding; classify IP against private CIDR list (RFC1918, RFC4193, loopback, link-local). Deny if any hop resolves internal.
**References:**
- OWASP SSRF Prevention: https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html
- RFC1918 private addressing: https://www.rfc-editor.org/rfc/rfc1918

### 10. Future Metadata / XSS Risks
**Description:** If you later fetch page titles or previews, returned HTML/JS could inject content.
**Impact:** Stored or reflected XSS in analytics UI.
**Mitigations:**
- Strict HTML sanitization & escaping.
- Prefer server‑side headless fetch with safe parsing; never render raw remote HTML.
**Extra techniques:** Apply Content-Security-Policy (CSP) on preview page, strip `<script>` and dangerous attributes (`on*`) using a sanitizer.
**References:**
- OWASP XSS Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Cross_Site_Scripting_Prevention_Cheat_Sheet.html
- CSP spec: https://www.w3.org/TR/CSP3/

### 11. Dangerous URL Schemes
**Description:** `javascript:`, `data:`, `file:`, `ftp:` schemes abused for execution or exfiltration.
**Impact:** Script execution or user confusion.
**Mitigations:**
- Enforce `http` / `https` only.
- Reject others pre‑persist.
**References:**
- MDN Safe URL schemes: https://developer.mozilla.org/en-US/docs/Web/HTTP/Basics_of_HTTP/Data_URIs
- RFC3986 scheme definition: https://www.rfc-editor.org/rfc/rfc3986

### 12. Replay / Idempotency Abuse
**Description:** Repeated encode requests for same URL to consume resources.
**Impact:** Wasteful DB hits.
**Mitigations:**
- Idempotent encode: return existing slug if URL already stored.
- Optional Idempotency-Key for future complex operations.
**Extra techniques:** Introduce request-level idempotency key header for bulk API operations; track hash of URL to short-circuit earlier.
**References:**
- Idempotency guidance (Stripe style): https://stripe.com/docs/idempotency

### 13. Sequence Corruption / Reset
**Description:** Manual tampering with PostgreSQL sequence (reset backwards).
**Impact:** Potential slug duplication risk if logic altered.
**Mitigations:**
- Restrict sequence DDL privileges.
- Monitor monotonicity; alert on regressions.
- Periodic snapshot of last sequence value.
**Extra techniques:** Nightly cron verifying `currval(link_seq)` strictly > previous snapshot; if regression, raise critical alert.
**References:**
- PostgreSQL Sequences Docs: https://www.postgresql.org/docs/current/sql-createsequence.html

### 14. Side-Channel Inference
**Description:** Statistical analysis of slug distribution to infer traffic volume/time.
**Impact:** Leakage of business metrics.
**Mitigations:**
- Strong mixing (current permutation adequate for casual inference).
- If needed, switch to AES-CTR or FPE for stronger diffusion.
**Extra techniques:** If necessary, randomize low bits (e.g., XOR with small PRF) before permutation; add jitter to 404 timing.
**References:**
- Timing attacks overview (OWASP): https://owasp.org/www-community/attacks/Timing_Attack

### 15. Dependency / Supply Chain Vulnerabilities
**Description:** Exploits in third-party libraries (gin, migrate, redis client).
**Impact:** Remote code execution / data leaks.
**Mitigations:**
- Regular dependency scanning (gosec, `go list -m -u all`).
- Vendor lock & reproducible builds.
- Track CVEs; apply patches promptly.
**Extra techniques:** Automate CVE scanning via `govulncheck`; maintain SBOM (Software Bill of Materials) using `syft`.
**References:**
- Go vulncheck: https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck
- OWASP Dependency-Check: https://owasp.org/www-project-dependency-check/

### 16. Transport Security / MITM
**Description:** Plain HTTP allows interception or alteration.
**Impact:** Credential theft, content tampering.
**Mitigations:**
- Enforce HTTPS (reverse proxy / ingress). HSTS headers.
- Strong TLS configuration; no weak cipher suites.
**Extra techniques:** Enforce TLS 1.2+; set HSTS header (`Strict-Transport-Security`); enable OCSP stapling.
**References:**
- OWASP TLS Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Protection_Cheat_Sheet.html

### 17. Redis / DB Credential Exposure
**Description:** Exposed service ports or overly privileged accounts.
**Impact:** Unauthorized data access, cache poisoning.
**Mitigations:**
- Private network segmentation; firewall rules.
- Least privilege users (avoid superuser for app).
- Rotate credentials; avoid embedding in images.
**Extra techniques:** Bind Redis/Postgres to private interface; rotate credentials quarterly; enable network ACLs / SGs.
**References:**
- Postgres security checklist: https://www.postgresql.org/docs/current/security.html

### 18. Sensitive Data in Logs
**Description:** Logging full URLs with embedded tokens / secrets.
**Impact:** Credential leakage through log aggregation.
**Mitigations:**
- Redact query parameters with sensitive names (token,key,auth).
- Configurable log level; minimize in production.
**Extra techniques:** Introduce structured logging with field-level redaction; use allowlist for logged query params.
**References:**
- OWASP Logging Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html

### 19. Oversized or Malformed URLs
**Description:** Extremely long or malformed inputs stress validation code.
**Impact:** CPU overhead, potential parser edge case bugs.
**Mitigations:**
- Enforce max length (e.g. 2048 chars).
- Early reject invalid UTF‑8 or control characters.
**Extra techniques:** Validate using RFC3986 parser; reject control chars (`< 0x20`) and Surrogate pairs in UTF‑8.
**References:**
- RFC3986: https://www.rfc-editor.org/rfc/rfc3986
- Go net/url docs: https://pkg.go.dev/net/url

### 20. Unicode / Punycode Homoglyph Domains
**Description:** Domains visually mimic trusted sites using Unicode.
**Impact:** Phishing success likelihood increases.
**Mitigations:**
- Normalize & optionally flag punycode domains.
- Maintain optional homoglyph blacklist.
**Extra techniques:** Normalize using IDNA (golang.org/x/net/idna) then classify suspicious mixed-script usage.
**References:**
- Unicode Security Mechanisms: https://www.unicode.org/reports/tr36/
- IDNA (Internationalized Domain Names): https://www.rfc-editor.org/rfc/rfc5890

### 21. Timing Discrepancies (Existence Oracle)
**Description:** Different response times for existing vs non‑existing slugs.
**Impact:** Enumeration accelerated by timing analysis.
**Mitigations:**
- Uniform execution path for misses (constant-ish time).
- Cache negative lookups if necessary (with short TTL).
**Extra techniques:** Introduce constant-time negative lookup path; optionally cache negative results with very short TTL to flatten latency.
**References:**
- OWASP Timing Attack (as above)

### Summary of Core Defenses
- Strict input validation (scheme, length, private IP rejection).
- Rate limiting (encode & decode).
- Idempotent encode logic.
- Namespaced, short‑TTL cache; DB authoritative.
- Secret management & forward-only rotation.
- Monitoring: space utilization, sequence monotonicity, error rates.
- HTTPS enforcement & security headers.
- Operational playbooks (slug length upgrade, incident response).
- Dependency scanning & timely patching.

## Collision approaches when app is scaling up
When the application scales (higher write throughput, multi-node, multi-region), preventing slug collisions and ensuring long-term space availability requires active monitoring plus an adaptive growth strategy.

### 1. Monitoring & Alerting
Purpose: Detect approaching capacity early so you can lengthen slugs without emergency changes.
Implementation:
- Metric `current_seq`: last PostgreSQL sequence value used for slug generation.
- Compute `max_space = 62^SlugLength`.
- Compute `utilization_pct = (current_seq / max_space) * 100`.
Alert thresholds:
- 40% – Start planning the next slug length (capacity review, estimation of growth curve).
- 60% – Freeze major slug algorithm changes; schedule migration window for longer length.
- 80% – Switch ENCODE operations to use `SlugLength + 1` while continuing to DECODE old slugs (dual-mode length).
Dashboards:
- Space utilization % (gauge).
- New slugs per minute / hour (growth velocity).
- Projected days to 60% and 80% (simple linear regression over recent creation rate).
Pros:
- Simple, low overhead; no code-path changes until thresholds hit.
Cons:
- Reactive; requires discipline to act before exhaustion.

### 2. Sequence Partitioning  for Multi-Region
Purpose: Avoid collisions when each region has an independent generator by assigning disjoint arithmetic progressions.
How:
- Choose a stride `S` ≥ number of regions.
- Region i uses sequence: `start = i`, then values: `start + k*S` (k = 0,1,2,…).
- Persist the last issued value per region (e.g. in its own DB or metadata store).
- Apply the same permutation (`obfuscate64`) + cycle-walk after generating the raw regional number.
Example (S=5):
- Region A (i=0): 0,5,10,15,…
- Region B (i=1): 1,6,11,16,…
- Region C (i=2): 2,7,12,17,…
Pros:
- Deterministic. Zero collision by construction.
- Easy to reason about; simple math.
Cons:
- Manual coordination when adding regions (may require increasing stride).
- Wasted ID space if stride chosen much larger than needed.
- Harder to shrink/merge regions later.

### 3. Snowflake ID + Permutation
Purpose: Decouple slug generation from a central database sequence for high global scale and multi-region deployments.
How:
- Construct a 64-bit ID: `[timestamp | regionID | machineID | sequenceWithinMs]`.
- Ensure each component has enough bits; e.g. 41 ts, 5 region, 6 machine, 12 per-ms sequence.
- Run `obfuscate64` + cycle-walk; Base62 encode.
Pros:
- Horizontal scalability; no central sequence contention.
- Natural sharding / observability (components encode metadata).
- Collision-free if per-millisecond counter does not overflow.
Cons:
- Requires clock discipline (NTP drift can cause out-of-order timestamps).
- More complex configuration (bit allocation decisions).
- Slightly more CPU than pure DB sequence fetch.

### 4. Dual-Length Migration
Purpose: Increase addressable slug space smoothly without invalidating existing slugs.
How:
1. Deploy code accepting both old and new lengths in decode (regex or length branch).
2. Flip a feature flag to start generating only longer slugs.
3. Monitor ratio of new-length slugs; once dominant, de-emphasize old length in documentation.
Pros:
- Backward compatible; zero data rewrite.
- Can be rehearsed in staging before production switch.
Cons:
- Temporary complexity: two valid lengths in circulation.
- Monitoring required to confirm adoption.

### 5. Fallback Collision Handling
Purpose: Provide a defensive safety net if a collision ever appears due to unforeseen code regression or key misuse.
How:
- On unique constraint failure for INSERT (slug already exists mapping different URL):
  - Retry with next sequence value (bounded attempts, e.g. 2–3).
  - Optionally apply a secondary permutation key for retries.
- Emit structured log and alert for investigation.
Pros:
- Prevents hard failures from sporadic anomalies.
- Makes corruption or regression visible quickly.
Cons:
- Normally unused; code path might be untested if not exercised deliberately.
- Doesn’t solve exhaustion; only guards rare defects.

### 6. Operational Checklist
Purpose: Ensure sustained reliability and forward planning.
Items:
- Export `utilization_pct` metric.
- Alerts at 40 / 60 / 80 % utilization.
- Daily capacity forecast job.
- Distribution test on sample slugs (uniformity across Base62 positions).
- Document playbook for slug length upgrade.
- Secret key rotation procedure (new key applies to future slugs only).
- Evaluate Snowflake or partitioning when adding regions.
Pros:
- Institutionalizes proactive scaling.
Cons:
- Requires ongoing maintenance and observability investment.

### 7. Strategy Selection Guidance
Single-region moderate growth: Keep current sequence + permutation; monitor utilization.
Approaching space exhaustion (< 1 year projected): Prepare and execute a dual-length migration.
Early multi-region (2–5 regions): Use sequence partitioning (offset + step) to avoid immediate architectural overhaul.
Large global footprint (10+ regions / high write RPS): Adopt Snowflake IDs plus permutation and cycle-walk.
High secrecy / enumeration resistance requirements: Replace simple permutation with AES-CTR over a counter or a format-preserving encryption (FF1) step before cycle-walk.
Pros/Cons Trade-offs:
- Partitioning: simplest multi-region path; rigid when scaling region count.
- Snowflake: best long-term elasticity; higher complexity.
- Dual-length: trivial expansion of space; transient decoding complexity.
- Crypto permutation (AES/FPE): stronger obfuscation; added latency and dependence on crypto libs.