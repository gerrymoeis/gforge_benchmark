# Gothic Forge - Production Benchmark Endpoints

## 📍 Endpoints Created

### 1. `/benchmark/compute` - Pure Compute
**Purpose:** Test raw framework performance  
**Dependencies:** None  
**Cache-Control:** `no-store, no-cache, must-revalidate, private`  
**Response:** ~2KB HTML

**What it tests:**
- Framework overhead
- Request handling speed
- HTML rendering performance

**Expected performance:**
- 8,000-25,000 req/s
- 4-15ms p95 latency

---

### 2. `/benchmark/db` - Database-Backed
**Purpose:** Test performance with database queries  
**Dependencies:** CockroachDB (DATABASE_URL)  
**Cache-Control:** `no-store, no-cache, must-revalidate, private`  
**Response:** ~3KB HTML with data

**What it tests:**
- Database query performance
- Connection pooling
- Data serialization
- HTML rendering with data

**Query:**
```sql
SELECT id, title, created_at 
FROM posts 
ORDER BY created_at DESC 
LIMIT 10
```

**Expected performance:**
- 1,000-3,000 req/s
- 50-150ms p95 latency

---

### 3. `/benchmark/cache` - Cache-Backed
**Purpose:** Test performance with Redis/Valkey cache  
**Dependencies:** Valkey/Redis (VALKEY_URL or REDIS_URL), CockroachDB  
**Cache-Control:** `no-store, no-cache, must-revalidate, private`  
**Response:** ~2.5KB HTML

**What it tests:**
- Cache hit/miss performance
- Cache + database fallback
- Serialization overhead

**Cache strategy:**
- Key: `benchmark:posts`
- TTL: 60 seconds
- On miss: Query database + cache result

**Expected performance:**
- Cache hit: 5,000-10,000 req/s, 10-30ms p95
- Cache miss: 1,000-3,000 req/s, 50-150ms p95

---

### 4. `/benchmark/static` - Static Content
**Purpose:** Test CDN caching performance  
**Dependencies:** None  
**Cache-Control:** `public, max-age=3600, s-maxage=3600`  
**Response:** ~2KB HTML

**What it tests:**
- CDN caching (Cloudflare)
- Edge delivery performance
- Cache hit ratio

**Expected performance:**
- 10,000-50,000 req/s (CDN-limited)
- 5-25ms p95 latency

---

### 5. `/benchmark/health` - Health Check
**Purpose:** Verify benchmark endpoints are ready  
**Response:** JSON with configuration status

**Example response:**
```json
{
  "status": "ok",
  "timestamp": "2025-12-03T12:00:00Z",
  "endpoints": {
    "compute": "/benchmark/compute",
    "db": "/benchmark/db",
    "cache": "/benchmark/cache",
    "static": "/benchmark/static"
  },
  "config": {
    "database_configured": true,
    "cache_configured": true
  }
}
```

---

## 🚀 Testing Locally

### 1. Start the server
```bash
cd gothic_forge
go run ./cmd/server
```

### 2. Test endpoints
```bash
# Pure compute
curl http://localhost:8080/benchmark/compute

# Database (requires DATABASE_URL)
curl http://localhost:8080/benchmark/db

# Cache (requires VALKEY_URL/REDIS_URL)
curl http://localhost:8080/benchmark/cache

# Static
curl http://localhost:8080/benchmark/static

# Health check
curl http://localhost:8080/benchmark/health
```

---

## 📊 Setup Database for Testing

### 1. Run migration
```bash
# If using migrations
psql $DATABASE_URL < app/db/migrations/999_benchmark_posts.sql

# Or manually create table
psql $DATABASE_URL
```

### 2. Verify data
```sql
SELECT COUNT(*) FROM posts;
-- Should return 100
```

---

## ⚙️ Configuration

### Required Environment Variables

**For `/benchmark/db` and `/benchmark/cache`:**
```bash
DATABASE_URL=postgresql://user:pass@host:26257/dbname?sslmode=verify-full
```

**For `/benchmark/cache`:**
```bash
VALKEY_URL=redis://user:pass@host:6379/0
# or
REDIS_URL=redis://user:pass@host:6379/0
```

### Optional Configuration

**Connection pool (in code):**
```go
maxOpenConns: 25
maxIdleConns: 25
connMaxLifetime: 5m
```

---

## 🎯 Production Deployment

### 1. Deploy to Leapcell
```bash
# Build
go build -o server ./cmd/server

# Deploy (follow Leapcell docs)
```

### 2. Configure Cloudflare

**For `/benchmark/compute`, `/benchmark/db`, `/benchmark/cache`:**
- Bypass cache (Cache Level: Bypass)
- Or use Page Rule: `*benchmark/compute*` → Cache Level: Bypass

**For `/benchmark/static`:**
- Enable caching (Cache Level: Standard)
- Cache Everything page rule

### 3. Verify endpoints
```bash
# Replace with your domain
curl https://your-domain.com/benchmark/health
```

---

## 📈 Expected Response Times

### Local (no network latency)
- Compute: 1-5ms
- Database: 20-50ms (depends on DB location)
- Cache hit: 2-10ms
- Cache miss: 20-50ms
- Static: 1-5ms

### Production (with network)
- Compute: 10-30ms
- Database: 50-150ms (Singapore → Singapore)
- Cache hit: 15-40ms
- Cache miss: 50-150ms
- Static (CDN): 5-25ms

---

## 🔍 Troubleshooting

### "Database error"
- Check DATABASE_URL is set
- Verify database is accessible
- Run migration to create posts table

### "Cache not configured"
- Check VALKEY_URL or REDIS_URL is set
- Verify Redis/Valkey is accessible
- Test connection: `redis-cli -u $VALKEY_URL ping`

### Slow responses
- Check database location (should be same region)
- Check cache location (should be same region)
- Verify connection pool settings
- Check for network issues

---

## ✅ Next Steps

1. ✅ Endpoints created
2. ⏳ Test locally
3. ⏳ Deploy to production
4. ⏳ Create Next.js equivalent endpoints
5. ⏳ Run k6 benchmarks

**Status:** Gothic Forge endpoints ready for testing! 🚀
