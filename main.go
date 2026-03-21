package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/shubhampatil-7/chirpy-go.git/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries      *database.Queries
	platform       string
	JWTSECRET      string
	POLKAKEY       string
}

func main() {
	godotenv.Load()
	const filepathRoot = "."
	const port = "8080"
	dbUrl := os.Getenv("DB_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	polkaKey := os.Getenv("POLKA_KEY")
	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatalf("DB Not Connected: %v", err)
	}
	dbQueries := database.New(db)

	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		dbQueries:      dbQueries,
		platform:       "dev",
		JWTSECRET:      jwtSecret,
		POLKAKEY:       polkaKey,
	}

	router := http.NewServeMux()
	fsHandler := apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot))))
	router.Handle("/app/", fsHandler)

	router.HandleFunc("GET /api/healthz", handlerReadiness)
	router.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	router.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)

	router.HandleFunc("POST /api/users", apiCfg.handlerUsersCreate)
	router.HandleFunc("POST /api/login", apiCfg.handlerUserLogin)
	router.HandleFunc("POST /api/refresh", apiCfg.handlerUserRefresh)
	router.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)
	router.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerUpgradeUser)
	router.HandleFunc("PUT /api/users", apiCfg.handlerUserUpdate)

	router.HandleFunc("POST /api/chirps", apiCfg.handlerChripCreate)
	router.HandleFunc("GET /api/chirps", apiCfg.handlerGetChirps)
	router.HandleFunc("GET /api/chirps/{id}", apiCfg.handlerGetChirpByID)
	router.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.handlerChirpDelete)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(srv.ListenAndServe())
}
