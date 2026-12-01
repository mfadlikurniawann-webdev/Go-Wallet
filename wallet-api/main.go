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

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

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

func limitBodySize(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
