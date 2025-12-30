package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"encoding/json"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {
	// Cargar .env
	_ = godotenv.Load(".env")
	fmt.Println("DB_PASSWORD =", os.Getenv("DB_PASSWORD"))

	// Construir la cadena de conexión

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	// Conectar a PostgreSQL
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Probar conexión real
	if err := db.Ping(); err != nil {
		log.Fatal("No se pudo conectar a PostgreSQL: ", err)
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		// Comprobar DB en cada request (simple para empezar)
		if err := db.Ping(); err != nil {
			http.Error(w, "DB ERROR", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "Servidor OK + DB OK")
	})
	http.HandleFunc("/api/games", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT id, name, description, difficulty, is_active, created_at FROM games ORDER BY id`)
		if err != nil {
			http.Error(w, "DB query error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
	
		type Game struct {
			ID          int64  `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
			Difficulty  string `json:"difficulty"`
			IsActive    bool   `json:"is_active"`
			CreatedAt   string `json:"created_at"`
		}
	
		games := []Game{}
	
		for rows.Next() {
			var g Game
			var createdAt any
	
			err := rows.Scan(&g.ID, &g.Name, &g.Description, &g.Difficulty, &g.IsActive, &createdAt)
			if err != nil {
				http.Error(w, "DB scan error", http.StatusInternalServerError)
				return
			}
	
			// createdAt viene como time.Time normalmente; lo convertimos a string de forma simple
			g.CreatedAt = fmt.Sprint(createdAt)
	
			games = append(games, g)
		}
	
		w.Header().Set("Content-Type", "application/json")
		// JSON manual simple (para empezar sin librerías)
		fmt.Fprint(w, "[")
		for i, g := range games {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprintf(w,
				`{"id":%d,"name":%q,"description":%q,"difficulty":%q,"is_active":%t,"created_at":%q}`,
				g.ID, g.Name, g.Description, g.Difficulty, g.IsActive, g.CreatedAt,
			)
		}
		fmt.Fprint(w, "]")
	})

	http.HandleFunc("/api/scores", func(w http.ResponseWriter, r *http.Request) {
		// Only POST (and allow OPTIONS for browser preflight)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
	
		type ScoreRequest struct {
			GameID          int64  `json:"game_id"`
			Email           string `json:"email"`
			Name            string `json:"name"`
			Points          int    `json:"points"`
			DurationSeconds int    `json:"duration_seconds"`
		}
	
		var req ScoreRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}
	
		if req.GameID <= 0 {
			http.Error(w, "game_id is required", http.StatusBadRequest)
			return
		}
		if req.Points <= 0 {
			http.Error(w, "points must be > 0", http.StatusBadRequest)
			return
		}
	
		// Default demo user
		if req.Email == "" {
			req.Email = "demo@example.com"
		}
		if req.Name == "" {
			req.Name = "Demo User"
		}
	
		// Ensure game exists
		var gameExists bool
		if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM games WHERE id=$1)`, req.GameID).Scan(&gameExists); err != nil {
			http.Error(w, "DB error", http.StatusInternalServerError)
			return
		}
		if !gameExists {
			http.Error(w, "Game not found", http.StatusNotFound)
			return
		}
	
		// Ensure user exists (or create)
		var userID int64
		err := db.QueryRow(`
			INSERT INTO users (email, name, oauth_provider, oauth_subject, role)
			VALUES ($1, $2, 'local', $1, 'player')
			ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		`, req.Email, req.Name).Scan(&userID)
		if err != nil {
			http.Error(w, "DB user error", http.StatusInternalServerError)
			return
		}
	
		// Insert score
		var scoreID int64
		err = db.QueryRow(`
			INSERT INTO scores (user_id, game_id, points, duration_seconds)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, userID, req.GameID, req.Points, req.DurationSeconds).Scan(&scoreID)
		if err != nil {
			http.Error(w, "DB insert error", http.StatusInternalServerError)
			return
		}
	
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":%d,"status":"ok"}`, scoreID)
	})
	

	http.HandleFunc("/api/games/", func(w http.ResponseWriter, r *http.Request) {
		// expecting:
		// /api/games/{id}/leaderboard
		// /api/games/{id}/questions
	
		path := r.URL.Path
		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) != 4 || parts[0] != "api" || parts[1] != "games" {
			http.NotFound(w, r)
			return
		}
	
		gameID, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil {
			http.Error(w, "Invalid game id", http.StatusBadRequest)
			return
		}
	
		// ROUTE: /leaderboard
		if parts[3] == "leaderboard" {
			limit := 10
			rows, err := db.Query(`
				SELECT u.name, s.points, s.duration_seconds, s.played_at
				FROM scores s
				JOIN users u ON u.id = s.user_id
				WHERE s.game_id = $1
				ORDER BY s.points DESC, s.played_at DESC
				LIMIT $2
			`, gameID, limit)
			if err != nil {
				http.Error(w, "DB query error", http.StatusInternalServerError)
				return
			}
			defer rows.Close()
	
			type Row struct {
				UserName        string
				Points          int
				DurationSeconds any
				PlayedAt        any
			}
	
			results := []Row{}
			for rows.Next() {
				var rr Row
				if err := rows.Scan(&rr.UserName, &rr.Points, &rr.DurationSeconds, &rr.PlayedAt); err != nil {
					http.Error(w, "DB scan error", http.StatusInternalServerError)
					return
				}
				results = append(results, rr)
			}
	
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, "[")
			for i, rr := range results {
				if i > 0 {
					fmt.Fprint(w, ",")
				}
				fmt.Fprintf(w,
					`{"user_name":%q,"points":%d,"duration_seconds":%q,"played_at":%q}`,
					rr.UserName, rr.Points, fmt.Sprint(rr.DurationSeconds), fmt.Sprint(rr.PlayedAt),
				)
			}
			fmt.Fprint(w, "]")
			return
		}
	
		// ROUTE: /questions (mock questions)
		if parts[3] == "questions" {
			type Question struct {
				ID      int    `json:"id"`
				Text    string `json:"text"`
				Choices []string `json:"choices"`
				Answer  int    `json:"answer"` // index of correct choice
			}
	
			var qs []Question
			if gameID == 1 {
				qs = []Question{
					{ID: 1, Text: "What is the capital of France?", Choices: []string{"Berlin", "Madrid", "Paris", "Rome"}, Answer: 2},
					{ID: 2, Text: "2 + 2 = ?", Choices: []string{"3", "4", "5", "22"}, Answer: 1},
					{ID: 3, Text: "Which planet is known as the Red Planet?", Choices: []string{"Earth", "Mars", "Jupiter", "Venus"}, Answer: 1},
					{ID: 4, Text: "What does CPU stand for?", Choices: []string{"Central Processing Unit", "Computer Power Unit", "Core Process Utility", "Control Program Unit"}, Answer: 0},
					{ID: 5, Text: "Which ocean is the largest?", Choices: []string{"Atlantic", "Indian", "Pacific", "Arctic"}, Answer: 2},
				}
			} else {
				qs = []Question{
					{ID: 1, Text: "Who directed 'Inception'?", Choices: []string{"Christopher Nolan", "James Cameron", "Steven Spielberg", "Ridley Scott"}, Answer: 0},
					{ID: 2, Text: "In which year was the first 'Harry Potter' film released?", Choices: []string{"1999", "2001", "2005", "2011"}, Answer: 1},
					{ID: 3, Text: "Which movie features the quote 'I'll be back'?", Choices: []string{"Rocky", "The Terminator", "Titanic", "Jaws"}, Answer: 1},
					{ID: 4, Text: "Who played Jack in 'Titanic'?", Choices: []string{"Brad Pitt", "Leonardo DiCaprio", "Matt Damon", "Tom Cruise"}, Answer: 1},
					{ID: 5, Text: "Which film won Best Picture in 2020 (Oscars held in 2020)?", Choices: []string{"1917", "Joker", "Parasite", "Once Upon a Time in Hollywood"}, Answer: 2},
				}
			}
	
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(qs)
			return
		}
	
		http.NotFound(w, r)
	})
	
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CORS for local dev (Nuxt -> Go)
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	
		http.DefaultServeMux.ServeHTTP(w, r)
	})
	
	fmt.Println("Servidor escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
	
}
