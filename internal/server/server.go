package server

import (
    "log"
    "net/http"
    pprof "net/http/pprof"
    "os"
    "path/filepath"
    "strings"
    "time"

    "github.com/alexedwards/scs/v2"
    "github.com/alexedwards/scs/redisstore"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/go-chi/cors"
    "gothicforge3/internal/env"
)

var sessionManager *scs.SessionManager
// Sessions exposes the global session manager
func Sessions() *scs.SessionManager { return sessionManager }
// New creates the chi router with defaults
func New() *chi.Mux {
    r := chi.NewRouter()
    // Core middlewares
    r.Use(middleware.RequestID)
    r.Use(middleware.RealIP)
    r.Use(middleware.Recoverer)
    
    // Telemetry (timing headers, can be disabled via DISABLE_TELEMETRY=1)
    if !strings.EqualFold(strings.TrimSpace(env.Get("DISABLE_TELEMETRY", "")), "1") {
        r.Use(TimingHeadersMiddleware)
    }
    switch strings.ToLower(env.Get("LOG_FORMAT", "")) {
    case "json":
        r.Use(jsonLoggerMiddleware)
    case "off", "silent", "none":
        // no request logging middleware
    default:
        r.Use(middleware.Logger)
    }
    // Compression (can be disabled via DISABLE_COMPRESSION=1)
    // Uses optimized compression with smart content-type detection and size thresholds
    if !strings.EqualFold(strings.TrimSpace(env.Get("DISABLE_COMPRESSION", "")), "1") {
        r.Use(OptimizedCompressionMiddleware(5))
    }

    // CORS (can be disabled via DISABLE_CORS=1)
    if !strings.EqualFold(strings.TrimSpace(env.Get("DISABLE_CORS", "")), "1") {
        r.Use(configureCORS())
    }

    // Intelligent rate limiting with smart exemptions
    rateLimitConfig := LoadRateLimitConfig()
    r.Use(IntelligentRateLimiter(rateLimitConfig))

    // Sessions (cookie-based)
    sessionManager = scs.New()
    // 24h lifetime by default
    sessionManager.Lifetime = 24 * time.Hour
    sessionManager.Cookie.HttpOnly = true
    sessionManager.Cookie.SameSite = http.SameSiteLaxMode
    sessionManager.Cookie.Secure = env.Get("APP_ENV", "development") == "production"
    // Valkey/Redis session store if URL provided (optimized pool)
    ru := env.GetWithDeprecation("VALKEY_URL", "REDIS_URL", "cache")
    if ru != "" {
        config := DefaultCachePoolConfig()
        pool, err := CreateOptimizedCachePool(ru, config)
        if err != nil {
            log.Printf("Warning: Failed to create cache pool: %v", err)
        } else {
            sessionManager.Store = redisstore.New(pool)
            log.Printf("Cache pool initialized: MaxIdle=%d, MaxActive=%d, IdleTimeout=%v",
                config.MaxIdle, config.MaxActive, config.IdleTimeout)
        }
    }
    r.Use(sessionManager.LoadAndSave)

    // Content-Security-Policy (pre-computed for performance, can be disabled via DISABLE_CSP=1)
    if !strings.EqualFold(strings.TrimSpace(env.Get("DISABLE_CSP", "")), "1") {
        r.Use(OptimizedCSPMiddleware())
    }

    // CSRF (prod only, can be disabled via DISABLE_CSRF=1)
    if env.Get("APP_ENV", "development") == "production" {
        if !strings.EqualFold(strings.TrimSpace(env.Get("DISABLE_CSRF", "")), "1") {
            r.Use(CSRFMiddleware)
        }
    }

    // HTML cache headers for public pages (can be disabled via DISABLE_HTML_CACHE=1)
    if !strings.EqualFold(strings.TrimSpace(env.Get("DISABLE_HTML_CACHE", "")), "1") {
        r.Use(htmlCacheMiddleware)
    }

    // Static assets (CSS/JS/images)
    mountStatic(r)

    // pprof (dev or when enabled): /debug/pprof
    if env.Get("APP_ENV", "development") == "development" || strings.EqualFold(env.Get("PPROF_ENABLE", ""), "1") {
        r.Route("/debug/pprof", func(rr chi.Router) {
            rr.Get("/", pprof.Index)
            rr.Get("/cmdline", pprof.Cmdline)
            rr.Get("/profile", pprof.Profile)
            rr.Post("/symbol", pprof.Symbol)
            rr.Get("/symbol", pprof.Symbol)
            rr.Get("/trace", pprof.Trace)
            rr.Get("/{name}", func(w http.ResponseWriter, req *http.Request) {
                name := chi.URLParam(req, "name")
                h := pprof.Handler(name)
                h.ServeHTTP(w, req)
            })
        })
    }

    return r
}

func mountStatic(r *chi.Mux) {
    // Serve app/static under /static with optimized file serving
    // Uses http.ServeContent for zero-copy, ETag, Last-Modified, and Range support
    staticDir := detectStaticDir()
    
    fs := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
        // Get the file path (remove /static prefix)
        path := strings.TrimPrefix(req.URL.Path, "/static")
        if path == "" || path == "/" {
            http.NotFound(w, req)
            return
        }
        
        // Open the file
        fullPath := filepath.Join(staticDir, filepath.Clean(path))
        f, err := os.Open(fullPath)
        if err != nil {
            http.NotFound(w, req)
            return
        }
        defer f.Close()
        
        // Get file info for headers
        fi, err := f.Stat()
        if err != nil {
            http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            return
        }
        
        // Don't serve directories
        if fi.IsDir() {
            http.NotFound(w, req)
            return
        }
        
        // Determine content type based on file extension
        contentType := getContentType(path)
        if contentType != "" {
            w.Header().Set("Content-Type", contentType)
        }
        
        // Set cache headers (1 year for immutable assets)
        w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
        w.Header().Set("Vary", "Accept-Encoding")
        
        // Use http.ServeContent for:
        // - Zero-copy serving (sendfile on Linux)
        // - Automatic ETag generation
        // - Last-Modified header
        // - If-Modified-Since / If-None-Match handling (304 responses)
        // - Range request support (206 Partial Content)
        http.ServeContent(w, req, fi.Name(), fi.ModTime(), f)
    })
    
    r.Handle("/static/*", fs)
}

// getContentType returns the MIME type for a file based on its extension
func getContentType(path string) string {
    switch {
    case strings.HasSuffix(path, ".css"):
        return "text/css; charset=utf-8"
    case strings.HasSuffix(path, ".js"):
        return "application/javascript; charset=utf-8"
    case strings.HasSuffix(path, ".json"):
        return "application/json; charset=utf-8"
    case strings.HasSuffix(path, ".png"):
        return "image/png"
    case strings.HasSuffix(path, ".jpg"), strings.HasSuffix(path, ".jpeg"):
        return "image/jpeg"
    case strings.HasSuffix(path, ".gif"):
        return "image/gif"
    case strings.HasSuffix(path, ".svg"):
        return "image/svg+xml"
    case strings.HasSuffix(path, ".webp"):
        return "image/webp"
    case strings.HasSuffix(path, ".woff2"):
        return "font/woff2"
    case strings.HasSuffix(path, ".woff"):
        return "font/woff"
    case strings.HasSuffix(path, ".ttf"):
        return "font/ttf"
    case strings.HasSuffix(path, ".ico"):
        return "image/x-icon"
    case strings.HasSuffix(path, ".webmanifest"):
        return "application/manifest+json"
    case strings.HasSuffix(path, ".xml"):
        return "application/xml; charset=utf-8"
    case strings.HasSuffix(path, ".txt"):
        return "text/plain; charset=utf-8"
    default:
        return ""
    }
}



func detectStaticDir() string {
    if base := strings.TrimSpace(env.Get("GFORGE_BASEDIR", "")); base != "" {
        return filepath.Join(base, "app", "static")
    }
    wd, _ := os.Getwd()
    cur := wd
    for {
        if _, err := os.Stat(filepath.Join(cur, "go.mod")); err == nil {
            p := filepath.Join(cur, "app", "static")
            if _, err := os.Stat(p); err == nil {
                return p
            }
            break
        }
        parent := filepath.Dir(cur)
        if parent == cur { break }
        cur = parent
    }
    return filepath.Join("app", "static")
}

func configureCORS() func(http.Handler) http.Handler {
	origins := strings.TrimSpace(env.Get("CORS_ORIGINS", ""))
	
	// Pre-parse and cache origins list to avoid repeated parsing
	var allowedOrigins []string
	var allowCredentials bool
	
	if origins == "" {
		allowedOrigins = []string{"*"}
		allowCredentials = false
	} else {
		parts := strings.Split(origins, ",")
		allowedOrigins = make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				allowedOrigins = append(allowedOrigins, p)
			}
		}
		if len(allowedOrigins) == 0 {
			allowedOrigins = []string{"*"}
			allowCredentials = false
		} else {
			// Check if wildcard is present
			allowCredentials = true
			for _, o := range allowedOrigins {
				if o == "*" {
					allowCredentials = false
					break
				}
			}
		}
	}
	
	opts := cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: allowCredentials,
		MaxAge:           300,
	}
	
	return cors.Handler(opts)
}

func jsonLoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		entry := fmt.Sprintf(`{"time":"%s","ip":"%s","method":"%s","path":"%s","status":%d,"bytes":%d,"latency":"%s","ua":"%s"}`,
			time.Now().Format(time.RFC3339), r.RemoteAddr, r.Method, r.URL.Path, ww.Status(), ww.BytesWritten(), time.Since(start).String(), r.UserAgent())
		log.Println(entry)
	})
}

func htmlCacheMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet && r.Method != http.MethodHead {
            next.ServeHTTP(w, r)
            return
        }
        p := r.URL.Path
        if strings.HasPrefix(p, "/static/") || p == "/favicon.ico" || p == "/robots.txt" || p == "/sitemap.xml" || p == "/healthz" {
            next.ServeHTTP(w, r)
            return
        }

        ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
        next.ServeHTTP(ww, r)

        // Only consider HTML responses
        ct := strings.ToLower(strings.TrimSpace(ww.Header().Get("Content-Type")))
        if !strings.Contains(ct, "text/html") {
            return
        }

        // If response sets a cookie or request already has a session cookie, force private, no-store
        hasSetCookie := strings.TrimSpace(ww.Header().Get("Set-Cookie")) != ""
        hasSession := false
        if sessionManager != nil {
            if _, err := r.Cookie(sessionManager.Cookie.Name); err == nil {
                hasSession = true
            }
        }
        if hasSetCookie || hasSession || strings.EqualFold(strings.TrimSpace(r.Header.Get("HX-Request")), "true") {
            ww.Header().Set("Cache-Control", "private, no-store")
            addVary(ww.Header(), "Cookie")
            addVary(ww.Header(), "Accept")
            addVary(ww.Header(), "HX-Request")
            return
        }

        // Allow disabling via env
        if strings.EqualFold(strings.TrimSpace(env.Get("DISABLE_HTML_CACHE", "")), "1") ||
            strings.EqualFold(strings.TrimSpace(env.Get("DISABLE_HTML_CACHE", "")), "true") {
            return
        }

        // Public cacheable HTML
        ttl := 60
        if v := strings.TrimSpace(env.Get("CACHE_PUBLIC_TTL", "")); v != "" {
            if n, err := strconv.Atoi(v); err == nil && n >= 0 { ttl = n }
        }
        swr := 300
        if v := strings.TrimSpace(env.Get("CACHE_SWREVAL_TTL", "")); v != "" {
            if n, err := strconv.Atoi(v); err == nil && n >= 0 { swr = n }
        }
        ww.Header().Set("Cache-Control", fmt.Sprintf("public, s-maxage=%d, stale-while-revalidate=%d", ttl, swr))
        addVary(ww.Header(), "Cookie")
        addVary(ww.Header(), "Accept")
    })
}

func addVary(h http.Header, v string) {
    cur := h.Get("Vary")
    if cur == "" { h.Set("Vary", v); return }
    parts := strings.Split(cur, ",")
    for i := range parts { parts[i] = strings.TrimSpace(parts[i]) }
    for _, p := range parts {
        if strings.EqualFold(p, v) { return }
    }
    h.Set("Vary", cur+", "+v)
}
