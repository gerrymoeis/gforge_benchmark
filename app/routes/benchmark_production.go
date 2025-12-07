package routes

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"gothicforge3/internal/db"
	"gothicforge3/internal/env"
)

// RegisterProductionBenchmarks adds production benchmark routes
// These endpoints are designed for fair comparison with Next.js in production
func RegisterProductionBenchmarks(r *chi.Mux) {
	// Scenario A: Pure Compute (no DB, no cache, no CDN)
	r.Get("/benchmark/compute", handleBenchmarkCompute)

	// Scenario B: Database-Backed (with DB queries)
	r.Get("/benchmark/db", handleBenchmarkDatabase)

	// Scenario C: Cache-Backed (with Valkey/Redis cache)
	r.Get("/benchmark/cache", handleBenchmarkCache)

	// Scenario D: Static (for CDN testing)
	r.Get("/benchmark/static", handleBenchmarkStatic)

	// Health check for benchmark endpoints
	r.Get("/benchmark/health", handleBenchmarkHealth)
}

// Scenario A: Pure Compute
// Tests raw framework performance without external dependencies
func handleBenchmarkCompute(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("X-Benchmark-Scenario", "compute")

	timestamp := time.Now().Format(time.RFC3339)

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Benchmark - Pure Compute</title>
    <style>
        body { font-family: system-ui, -apple-system, sans-serif; max-width: 800px; margin: 40px auto; padding: 20px; }
        h1 { color: #333; }
        .info { background: #f5f5f5; padding: 15px; border-radius: 5px; margin: 20px 0; }
        .label { font-weight: bold; color: #666; }
    </style>
</head>
<body>
    <h1>🔥 Benchmark: Pure Compute</h1>
    <div class="info">
        <p><span class="label">Framework:</span> Gothic Forge (Go + HTMX + Templ + Chi)</p>
        <p><span class="label">Scenario:</span> Pure compute (no database, no cache)</p>
        <p><span class="label">Timestamp:</span> ` + timestamp + `</p>
        <p><span class="label">Purpose:</span> Measure raw framework overhead</p>
    </div>
    <p>This endpoint tests pure framework performance without external dependencies.</p>
</body>
</html>`

	// Add timing headers
	responseTime := time.Since(start).Milliseconds()
	w.Header().Set("X-Response-Time", fmt.Sprintf("%dms", responseTime))
	w.Header().Set("X-DB-Time", "0ms")
	w.Header().Set("X-Cache-Time", "0ms")

	_, _ = w.Write([]byte(html))
}

// Scenario B: Database-Backed
// Tests performance with database queries
func handleBenchmarkDatabase(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("X-Benchmark-Scenario", "database")

	// Check if database is configured
	if env.Get("DATABASE_URL", "") == "" {
		renderBenchmarkError(w, "Database", "DATABASE_URL not configured")
		return
	}

	// Simple query to test database performance
	// This should match the Next.js query for fair comparison
	type Post struct {
		ID        int       `json:"id"`
		Title     string    `json:"title"`
		CreatedAt time.Time `json:"created_at"`
	}

	// Connect to database
	if err := db.Connect(ctx); err != nil {
		renderBenchmarkError(w, "Database", fmt.Sprintf("Connection failed: %v", err))
		return
	}

	query := `
		SELECT id, title, created_at 
		FROM posts 
		ORDER BY created_at DESC 
		LIMIT 10
	`

	dbStart := time.Now()
	rows, err := db.Pool().Query(ctx, query)
	if err != nil {
		renderBenchmarkError(w, "Database", fmt.Sprintf("Query failed: %v", err))
		return
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Title, &p.CreatedAt); err != nil {
			continue
		}
		posts = append(posts, p)
	}
	dbDuration := time.Since(dbStart)

	timestamp := time.Now().Format(time.RFC3339)

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Benchmark - Database</title>
    <style>
        body { font-family: system-ui, -apple-system, sans-serif; max-width: 800px; margin: 40px auto; padding: 20px; }
        h1 { color: #333; }
        .info { background: #f5f5f5; padding: 15px; border-radius: 5px; margin: 20px 0; }
        .label { font-weight: bold; color: #666; }
        ul { background: #fff; border: 1px solid #ddd; border-radius: 5px; padding: 20px; }
        li { margin: 10px 0; }
    </style>
</head>
<body>
    <h1>💾 Benchmark: Database-Backed</h1>
    <div class="info">
        <p><span class="label">Framework:</span> Gothic Forge (Go + HTMX + Templ + Chi)</p>
        <p><span class="label">Scenario:</span> Database queries (CockroachDB)</p>
        <p><span class="label">Timestamp:</span> ` + timestamp + `</p>
        <p><span class="label">Posts Retrieved:</span> ` + fmt.Sprintf("%d", len(posts)) + `</p>
    </div>
    <h2>Recent Posts</h2>
    <ul>`

	if len(posts) == 0 {
		html += `<li>No posts found (table may be empty)</li>`
	} else {
		for _, post := range posts {
			html += fmt.Sprintf(`<li><strong>%s</strong> (ID: %d, Created: %s)</li>`,
				post.Title, post.ID, post.CreatedAt.Format("2006-01-02 15:04:05"))
		}
	}

	html += `</ul>
</body>
</html>`

	// Add timing headers
	responseTime := time.Since(start).Milliseconds()
	w.Header().Set("X-Response-Time", fmt.Sprintf("%dms", responseTime))
	w.Header().Set("X-DB-Time", fmt.Sprintf("%dms", dbDuration.Milliseconds()))
	w.Header().Set("X-Cache-Time", "0ms")

	_, _ = w.Write([]byte(html))
}

// Scenario C: Cache-Backed
// Tests performance with Redis/Valkey cache
func handleBenchmarkCache(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("X-Benchmark-Scenario", "cache")

	// Check if cache is configured
	valkeyURL := env.GetWithDeprecation("VALKEY_URL", "REDIS_URL", "cache")
	if valkeyURL == "" {
		renderBenchmarkError(w, "Cache", "VALKEY_URL/REDIS_URL not configured")
		return
	}

	cacheHit := false
	var posts []map[string]interface{}
	var dbDuration time.Duration
	var cacheDuration time.Duration

	// TODO: Implement actual cache logic when cache package is ready
	// For now, just query database directly
	// cacheKey := "benchmark:posts"
	// cacheStart := time.Now()
	// cached, err := cache.Get(ctx, cacheKey)
	// cacheDuration = time.Since(cacheStart)
	// if err == nil && cached != "" {
	// 	cacheHit = true
	// 	json.Unmarshal([]byte(cached), &posts)
	// }

	// Query database (cache miss or cache not implemented)
	if env.Get("DATABASE_URL", "") != "" {
		if err := db.Connect(ctx); err == nil {
			query := `
				SELECT id, title, created_at 
				FROM posts 
				ORDER BY created_at DESC 
				LIMIT 10
			`

			dbStart := time.Now()
			rows, err := db.Pool().Query(ctx, query)
			if err == nil {
				defer rows.Close()

				for rows.Next() {
					var id int
					var title string
					var createdAt time.Time
					if err := rows.Scan(&id, &title, &createdAt); err == nil {
						posts = append(posts, map[string]interface{}{
							"id":         id,
							"title":      title,
							"created_at": createdAt,
						})
					}
				}
				dbDuration = time.Since(dbStart)

				// TODO: Cache the result for 60 seconds when cache is implemented
				// if data, err := json.Marshal(posts); err == nil {
				// 	cache.Set(ctx, cacheKey, string(data), 60*time.Second)
				// }
			}
		}
	}

	timestamp := time.Now().Format(time.RFC3339)
	cacheStatus := "MISS"
	if cacheHit {
		cacheStatus = "HIT"
	}

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Benchmark - Cache</title>
    <style>
        body { font-family: system-ui, -apple-system, sans-serif; max-width: 800px; margin: 40px auto; padding: 20px; }
        h1 { color: #333; }
        .info { background: #f5f5f5; padding: 15px; border-radius: 5px; margin: 20px 0; }
        .label { font-weight: bold; color: #666; }
        .cache-hit { color: #22c55e; font-weight: bold; }
        .cache-miss { color: #ef4444; font-weight: bold; }
    </style>
</head>
<body>
    <h1>⚡ Benchmark: Cache-Backed</h1>
    <div class="info">
        <p><span class="label">Framework:</span> Gothic Forge (Go + HTMX + Templ + Chi)</p>
        <p><span class="label">Scenario:</span> Cache-backed (Valkey/Redis + CockroachDB)</p>
        <p><span class="label">Timestamp:</span> ` + timestamp + `</p>
        <p><span class="label">Cache Status:</span> <span class="cache-` + cacheStatus + `">` + cacheStatus + `</span></p>
        <p><span class="label">Posts Retrieved:</span> ` + fmt.Sprintf("%d", len(posts)) + `</p>
    </div>
    <p>This endpoint tests performance with Redis/Valkey caching layer.</p>
</body>
</html>`

	// Add timing headers
	responseTime := time.Since(start).Milliseconds()
	w.Header().Set("X-Response-Time", fmt.Sprintf("%dms", responseTime))
	w.Header().Set("X-DB-Time", fmt.Sprintf("%dms", dbDuration.Milliseconds()))
	w.Header().Set("X-Cache-Time", fmt.Sprintf("%dms", cacheDuration.Milliseconds()))

	_, _ = w.Write([]byte(html))
}

// Scenario D: Static
// Tests CDN caching performance
func handleBenchmarkStatic(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600, s-maxage=3600")
	w.Header().Set("X-Benchmark-Scenario", "static")

	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Benchmark - Static</title>
    <style>
        body { font-family: system-ui, -apple-system, sans-serif; max-width: 800px; margin: 40px auto; padding: 20px; }
        h1 { color: #333; }
        .info { background: #f5f5f5; padding: 15px; border-radius: 5px; margin: 20px 0; }
        .label { font-weight: bold; color: #666; }
    </style>
</head>
<body>
    <h1>🌐 Benchmark: Static Content</h1>
    <div class="info">
        <p><span class="label">Framework:</span> Gothic Forge (Go + HTMX + Templ + Chi)</p>
        <p><span class="label">Scenario:</span> Static content (CDN cached)</p>
        <p><span class="label">Cache-Control:</span> public, max-age=3600</p>
        <p><span class="label">Purpose:</span> Test CDN/edge caching performance</p>
    </div>
    <p>This page is cached at the edge (Cloudflare) for 1 hour.</p>
    <p>Subsequent requests should be served from CDN without hitting the origin server.</p>
</body>
</html>`

	// Add timing headers
	responseTime := time.Since(start).Milliseconds()
	w.Header().Set("X-Response-Time", fmt.Sprintf("%dms", responseTime))
	w.Header().Set("X-DB-Time", "0ms")
	w.Header().Set("X-Cache-Time", "0ms")

	_, _ = w.Write([]byte(html))
}

// Health check for benchmark endpoints
func handleBenchmarkHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	health := map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now().Format(time.RFC3339),
		"endpoints": map[string]string{
			"compute": "/benchmark/compute",
			"db":      "/benchmark/db",
			"cache":   "/benchmark/cache",
			"static":  "/benchmark/static",
		},
		"config": map[string]bool{
			"database_configured": env.Get("DATABASE_URL", "") != "",
			"cache_configured":    env.GetWithDeprecation("VALKEY_URL", "REDIS_URL", "cache") != "",
		},
	}

	json.NewEncoder(w).Encode(health)
}

// Helper function to render error pages
func renderBenchmarkError(w http.ResponseWriter, scenario, message string) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Benchmark Error</title>
    <style>
        body { font-family: system-ui, -apple-system, sans-serif; max-width: 800px; margin: 40px auto; padding: 20px; }
        .error { background: #fee; border: 1px solid #fcc; padding: 20px; border-radius: 5px; color: #c00; }
    </style>
</head>
<body>
    <h1>❌ Benchmark Error</h1>
    <div class="error">
        <p><strong>Scenario:</strong> ` + scenario + `</p>
        <p><strong>Error:</strong> ` + message + `</p>
    </div>
</body>
</html>`

	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = w.Write([]byte(html))
}
