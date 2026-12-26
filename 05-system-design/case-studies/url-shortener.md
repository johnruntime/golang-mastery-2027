# Case Study: Scaling a URL Shortener

Start with the [working project](../../09-real-world-projects/02-url-shortener/README.md), then ask what breaks as traffic grows.

## Requirements

- Create a short link; redirect it.
- Redirects should be fast and stay available.
- A stored link must not be lost.

## Estimate first

These are assumed figures for practice, not measurements.

| Quantity | Assumption or result |
|----------|----------------------|
| New links | 1 million per day, about 12 per second on average |
| Redirects | 100 per link created, about 1,160 per second on average |
| Peak | 5 times average, about 5,800 redirects per second |
| Storage | 500 bytes per link, about 0.5 GB per day, 183 GB per year before indexes and replicas |

The workload is read-heavy, so optimise reads.

## Stage 1: one instance, one database

Replace the map with PostgreSQL, using the code as primary key. This is often enough. Measure before adding parts.

## Stage 2: replicas and a cache

```mermaid
flowchart LR
  C[Client] --> LB[Load balancer]
  LB --> A1[API 1]
  LB --> A2[API 2]
  A1 & A2 --> R[(Redis cache)]
  A1 & A2 -->|writes| P[(Primary DB)]
  A1 & A2 -->|cache misses| F[(Read replica)]
  P -.replication.-> F
```

The API holds no state, so it can scale horizontally.

**Cache-aside:** read the cache; on a miss read the database, then fill the cache with a TTL.

```mermaid
sequenceDiagram
  participant A as API
  participant R as Redis
  participant D as Database
  A->>R: GET code
  R-->>A: miss
  A->>D: SELECT target
  D-->>A: target
  A->>R: SET code target EX 3600
```

## Stage 3: sharding

Only when one primary cannot take the writes or hold the data. Hashing the code spreads load well. Range sharding by creation time would send all new writes to one shard.

## Trade-offs

| Decision | Option | Cost |
|----------|--------|------|
| Code generation | Random | Must handle collisions |
| | Sequential counter | Guessable; counter can become a bottleneck |
| Redirect status | 301 | Browsers cache it, so you lose click counts and control |
| | 302 | More requests reach you |
| Replication | Asynchronous | A new link may be missing on a replica for a moment |

## Failure questions

1. Redis goes down. Can the database take the full read load?
2. A popular key expires and thousands of requests miss at once. (Look up `singleflight`.)
3. A replica lags. Should a miss fall back to the primary? What could an attacker do with random codes?
