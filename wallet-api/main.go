// wallet-api adalah REST API e-wallet sederhana.
//
// Alur dependensi (dibaca dari luar ke dalam):
//
//	HTTP request -> Handler (Gin) -> Service (aturan bisnis) -> Repository (SQL) -> Postgres
//
// Setiap lapisan hanya mengenal lapisan di bawahnya, sehingga mudah dites
// (Service bisa dites tanpa database dengan memakai mock Repository).
package main

import (
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"wallet-api/internal/auth"
	"wallet-api/internal/config"
	"wallet-api/internal/database"
	"wallet-api/internal/risk"
	"wallet-api/internal/user"
	"wallet-api/internal/wallet"
	"wallet-api/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		// Sengaja tidak mencetak DATABASE_URL karena berisi password.
		log.Fatalf("gagal konek ke database: %v", err)
	}
	defer db.Close()
	log.Println("terhubung ke database")

	tokens := auth.NewTokenManager(cfg.JWTSecret, 24*time.Hour)

	// Kalau risk-service (Rust) belum dijalankan, kita tetap bisa belajar
	// bagian Go dulu: semua transfer otomatis diizinkan.
	var checker risk.Checker
	if cfg.RiskServiceURL == "" {
		log.Println("PERINGATAN: RISK_SERVICE_URL kosong, semua transfer otomatis diizinkan")
		checker = risk.AllowAllChecker{}
	} else {
		log.Printf("memakai risk-service di %s", cfg.RiskServiceURL)
		checker = risk.NewHTTPChecker(cfg.RiskServiceURL)
	}

	// Rakit semua lapisan (dependency injection manual, tanpa framework).
	userService := user.NewService(user.NewPostgresRepository(db), tokens)
	walletService := wallet.NewService(wallet.NewPostgresRepository(db), checker)

	router := gin.Default()
	// Jangan percaya header X-Forwarded-For dari sembarang client (bisa dipalsukan).
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatal(err)
	}
	router.Use(limitBodySize(1 << 20)) // tolak body request > 1 MB
	router.Use(securityHeaders())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// UI sederhana di http://localhost:8080 (file-nya ada di folder web/static).
	if err := registerUI(router); err != nil {
		log.Fatal(err)
	}

	api := router.Group("/api")
	user.NewHandler(userService).RegisterRoutes(api) // publik: /api/register, /api/login

	protected := api.Group("", auth.Middleware(tokens)) // wajib JWT
	wallet.NewHandler(walletService).RegisterRoutes(protected)

	// Pakai http.Server dengan timeout (router.Run tidak punya timeout),
	// supaya koneksi lambat/nakal tidak bisa menahan server selamanya.
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("wallet-api berjalan di http://localhost:%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// registerUI menyajikan halaman UI di "/" dan file CSS/JS di "/assets/...".
func registerUI(router *gin.Engine) error {
	static, err := fs.Sub(web.Files, "static")
	if err != nil {
		return err
	}
	index, err := fs.ReadFile(static, "index.html")
	if err != nil {
		return err
	}

	router.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
	router.StaticFS("/assets", http.FS(static))
	return nil
}

// securityHeaders menambahkan header keamanan dasar di setiap response.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		// Browser hanya boleh memuat script/style dari server ini sendiri (mencegah XSS).
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff") // jangan tebak-tebak tipe file
		h.Set("X-Frame-Options", "DENY")           // cegah halaman di-embed (clickjacking)
		h.Set("Referrer-Policy", "no-referrer")
		c.Next()
	}
}

func limitBodySize(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
