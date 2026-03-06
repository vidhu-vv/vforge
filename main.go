package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"

	"github.com/google/uuid"
)

var db *sql.DB

type AnalysisReq struct {
	URL   string `json:"url"`
	Count int    `json:"count"`
}

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("DOTENV Failed to Load.")
		return
	}

	db_admin := os.Getenv("DB_ADMIN")
	db_secret := os.Getenv("DB_SECRET")

	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/vforge?parseTime=true", db_admin, db_secret)

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to load DB: %s", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("Database is unreachable: %s", err)
	}

	fmt.Println("Successfully connected to DB")

	fmt.Println("Starting DB Processes...")

	r := chi.NewRouter()

	r.Use(middleware.Logger)

	r.Route("/api/analyze", func(r chi.Router) {

		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			var req AnalysisReq

			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}

			job_id := uuid.New().String()

			var query string = "INSERT INTO jobs (id, status, target_url, ping_count) VALUES (?, ?, ?, ?)"
			_, err = db.Exec(query, job_id, "PENDING", req.URL, req.Count)
			if err != nil {
				log.Println("Database Error", err)
				http.Error(w, "Failed to save job.", http.StatusInternalServerError)
				return
			}

			fmt.Printf("Job Queued: %s for %s\n", job_id, req.URL)
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			json.NewEncoder(w).Encode(map[string]string{
				"job_id": job_id,
				"status": "PENDING",
			})

		})

		r.Get("/{job_id}", func(w http.ResponseWriter, r *http.Request) {
			job_id := chi.URLParam(r, "job_id")
			w.Write([]byte("Looking for Job: " + job_id))
		})
	})

	fmt.Println("Starting server on port 8080.")
	log.Fatal(http.ListenAndServe(":8080", r))

}
