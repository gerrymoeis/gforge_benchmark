# Deploy Gothic Forge to Leapcell - Step by Step

## 🎯 Overview

This guide walks you through deploying Gothic Forge with benchmark endpoints to Leapcell.

---

## 📋 Prerequisites

- [ ] Leapcell account (https://leapcell.io/)
- [ ] Git repository with Gothic Forge code
- [ ] CockroachDB database URL
- [ ] Aiven Valkey/Redis URL

---

## 🚀 Deployment Steps

### Step 1: Prepare Your Code

**Ensure benchmark endpoints are included:**
```bash
# Check file exists
ls app/routes/benchmark_production.go

# Check it's registered in routes.go
grep "RegisterProductionBenchmarks" app/routes/routes.go
```

**Commit changes:**
```bash
git add .
git commit -m "Add production benchmark endpoints"
git push origin main
```

### Step 2: Create Leapcell Project

1. Go to https://leapcell.io/dashboard
2. Click "New Project"
3. Connect your Git repository
4. Select branch: `main`

### Step 3: Configure Build Settings

**Build Command:**
```bash
go build -o server ./cmd/server
```

**Start Command:**
```bash
./server
```

**Port:**
```
8080
```

**Region:**
```
Singapore (ap-southeast-1)
```

### Step 4: Set Environment Variables

**In Leapcell Dashboard → Settings → Environment Variables:**

```bash
# Required
DATABASE_URL=postgresql://user:pass@host.cockroachlabs.cloud:26257/benchmark?sslmode=verify-full
VALKEY_URL=redis://default:pass@host.aivencloud.com:port/0

# Optional
APP_ENV=production
HTTP_HOST=0.0.0.0
HTTP_PORT=8080
```

**Important:** Use the SAME DATABASE_URL and VALKEY_URL that Next.js will use!

### Step 5: Deploy

Click "Deploy" button in Leapcell dashboard.

**Expected deployment time:** 2-5 minutes

**Watch logs for:**
```
Building...
✓ Build successful
Starting server...
Gothic Forge v3 listening at http://0.0.0.0:8080
✓ Deployment successful
```

### Step 6: Get Deployment URL

**Leapcell will provide:**
```
https://your-app-name.leapcell.app
```

**Or custom domain:**
```
https://your-domain.com
```

### Step 7: Run Database Migration

**Option A: Using psql**
```bash
psql $DATABASE_URL -f app/db/migrations/999_benchmark_posts.sql
```

**Option B: Using Leapcell console**
1. Open Leapcell console
2. Connect to database
3. Run migration SQL

**Verify:**
```sql
SELECT COUNT(*) FROM posts;
-- Should return 100
```

### Step 8: Test Deployment

```bash
# Set your URL
$URL = "https://your-app.leapcell.app"

# Test health check
curl $URL/benchmark/health

# Test compute
curl $URL/benchmark/compute

# Test database
curl $URL/benchmark/db

# Test cache
curl $URL/benchmark/cache

# Test static
curl $URL/benchmark/static
```

**All should return 200 OK**

---

## 🔧 Configure Cloudflare (If Using)

### Step 1: Add Domain to Cloudflare

1. Go to Cloudflare dashboard
2. Add site
3. Update nameservers

### Step 2: Point to Leapcell

**DNS Settings:**
```
Type: CNAME
Name: @
Target: your-app.leapcell.app
Proxy: Enabled (orange cloud)
```

### Step 3: Configure Page Rules

**Rule 1: Bypass cache for benchmark tests**
```
URL: *your-domain.com/benchmark/compute*
Settings:
  - Cache Level: Bypass
```

**Rule 2: Bypass cache for database**
```
URL: *your-domain.com/benchmark/db*
Settings:
  - Cache Level: Bypass
```

**Rule 3: Bypass cache for cache test**
```
URL: *your-domain.com/benchmark/cache*
Settings:
  - Cache Level: Bypass
```

**Rule 4: Cache static content**
```
URL: *your-domain.com/benchmark/static*
Settings:
  - Cache Level: Cache Everything
  - Edge Cache TTL: 1 hour
```

### Step 4: Verify Cloudflare

```bash
# Check if Cloudflare is active
curl -I https://your-domain.com/benchmark/compute

# Look for Cloudflare headers:
# cf-ray: ...
# cf-cache-status: BYPASS (for compute/db/cache)
# cf-cache-status: HIT (for static, after first request)
```

---

## ✅ Deployment Verification

### Health Check

```bash
curl https://your-domain.com/benchmark/health
```

**Expected response:**
```json
{
  "status": "ok",
  "timestamp": "2025-12-07T...",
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

**✅ Both should be true!**

### Response Size Check

```bash
# Gothic Forge
$gf = Invoke-WebRequest -Uri "https://your-domain.com/benchmark/compute"
Write-Host "Size: $($gf.Content.Length) bytes"

# Should be ~1,033 bytes
```

### Performance Check

```bash
# Quick response time test
Measure-Command { Invoke-WebRequest -Uri "https://your-domain.com/benchmark/compute" }

# Should be < 100ms from Singapore
```

---

## 🚨 Common Issues

### "502 Bad Gateway"
- Server not starting
- Check Leapcell logs
- Verify build command
- Check start command

### "Database connection failed"
- DATABASE_URL not set
- Database not accessible
- SSL mode incorrect
- Check connection string format

### "Cache connection failed"
- VALKEY_URL not set
- Redis not accessible
- Check connection string format

### "404 Not Found"
- Routes not registered
- Check RegisterProductionBenchmarks() is called
- Verify deployment includes latest code

---

## 📊 Expected Performance

### From Singapore
- Compute: 20-50ms
- Database: 50-150ms
- Cache hit: 30-80ms
- Cache miss: 50-150ms
- Static (CDN): 5-25ms

### From Other Regions
- Add network latency (50-300ms)
- CDN should still be fast (5-50ms)

---

## ✅ Deployment Complete

Once all checks pass:
- ✅ Gothic Forge is deployed
- ✅ All endpoints working
- ✅ Database connected
- ✅ Cache connected
- ✅ Ready for benchmarking

**Next:** Deploy Next.js to Vercel
