package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

// ─── Vibe Keywords Mapping ───────────────────────────────────────

var vibeKeywords = map[string][]string{
	"happy":     {"happy", "joy", "upbeat", "feel good", "sunny", "bright", "cheerful", "dance"},
	"sad":       {"sad", "melancholy", "rainy day", "heartbreak", "tears", "lonely", "blue"},
	"energetic": {"energetic", "workout", "pump up", "hype", "party", "club", "edm", "dance"},
	"chill":     {"chill", "lofi", "relax", "study", "sleep", "ambient", "calm", "peaceful"},
	"romantic":  {"romantic", "love", "date night", "slow dance", "intimate", "passion"},
	"nostalgic": {"nostalgic", "throwback", "90s", "2000s", "childhood", "memories", "retro"},
	"angry":     {"angry", "rage", "metal", "hard rock", "aggressive", "intense"},
	"focus":     {"focus", "concentration", "deep work", "coding", "instrumental", "classical"},
	"road trip": {"road trip", "driving", "highway", "adventure", "travel", "freedom"},
	"rainy":     {"rainy", "cozy", "coffee shop", "window", "thunderstorm", "warm"},
}

var genreSeeds = map[string][]string{
	"pop":        {"pop", "dance pop", "synth pop"},
	"rock":       {"rock", "indie rock", "alternative"},
	"hip-hop":    {"hip hop", "rap", "trap"},
	"electronic": {"electronic", "edm", "house", "techno"},
	"r&b":        {"r&b", "soul", "funk"},
	"country":    {"country", "folk", "acoustic"},
	"jazz":       {"jazz", "blues", "smooth"},
	"classical":  {"classical", "orchestra", "piano"},
	"k-pop":      {"k-pop", "korean", "idol"},
	"latin":      {"latin", "reggaeton", "salsa", "bachata"},
}

// ─── Database Setup ──────────────────────────────────────────────

func initDB() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/spotify_playlist?sslmode=disable"
	}

	var err error
	db, err = sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Create tables
	db.Exec(`CREATE TABLE IF NOT EXISTS playlists (
		id TEXT PRIMARY KEY,
		prompt TEXT NOT NULL,
		spotify_id TEXT,
		track_count INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)

	db.Exec(`CREATE TABLE IF NOT EXISTS tracks (
		id TEXT PRIMARY KEY,
		playlist_id TEXT NOT NULL,
		spotify_id TEXT,
		name TEXT,
		artist TEXT,
		album TEXT,
		FOREIGN KEY (playlist_id) REFERENCES playlists(id)
	)`)
}

// ─── Vibe Analyzer ───────────────────────────────────────────────

type VibeResult struct {
	Vibe     string   `json:"vibe"`
	Genres   []string `json:"genres"`
	Keywords []string `json:"keywords"`
	Energy   float64  `json:"energy"`
	Valence  float64  `json:"valence"`
}

func analyzeVibe(prompt string) VibeResult {
	promptLower := strings.ToLower(prompt)
	result := VibeResult{
		Genres:  []string{},
		Energy:  0.5,
		Valence: 0.5,
	}

	// Detect vibe
	for vibe, keywords := range vibeKeywords {
		for _, kw := range keywords {
			if strings.Contains(promptLower, kw) {
				result.Vibe = vibe
				result.Keywords = append(result.Keywords, kw)
				break
			}
		}
		if result.Vibe != "" {
			break
		}
	}

	// Default vibe
	if result.Vibe == "" {
		result.Vibe = "eclectic"
	}

	// Detect genres
	for genre, seeds := range genreSeeds {
		for _, seed := range seeds {
			if strings.Contains(promptLower, seed) {
				result.Genres = append(result.Genres, genre)
				break
			}
		}
	}

	// Set energy/vibe based on vibe
	switch result.Vibe {
	case "happy", "energetic", "party":
		result.Energy = 0.8
		result.Valence = 0.8
	case "sad", "rainy":
		result.Energy = 0.3
		result.Valence = 0.3
	case "chill", "focus":
		result.Energy = 0.4
		result.Valence = 0.6
	case "romantic":
		result.Energy = 0.5
		result.Valence = 0.7
	case "angry":
		result.Energy = 0.9
		result.Valence = 0.2
	case "nostalgic":
		result.Energy = 0.5
		result.Valence = 0.5
	default:
		result.Energy = 0.5 + rand.Float64()*0.3
		result.Valence = 0.4 + rand.Float64()*0.4
	}

	if len(result.Genres) == 0 {
		result.Genres = []string{"pop", "indie"}
	}

	return result
}

// ─── Mock Track Generator (replace with real Spotify API) ────────

type Track struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Artist string `json:"artist"`
	Album  string `json:"album"`
}

func generateMockTracks(vibe VibeResult, count int) []Track {
	tracks := []Track{}
	trackNames := map[string][]string{
		"happy":     {"Sunshine", "Good Vibes", "Dancing Queen", "Walking on Sunshine", "Uptown Funk"},
		"sad":       {"Someone Like You", "All Too Well", "Fix You", "The Night We Met", "Skinny Love"},
		"energetic": {"Titanium", "Levels", "Don't Stop Me Now", "Stronger", "Thunder"},
		"chill":     {"Snowman", "Holocene", "Watermelon Sugar", "Breathe Me", "The Less I Know"},
		"romantic":  {"Perfect", "All of Me", "Thinking Out Slow", "At Last", "Make You Feel My Love"},
		"nostalgic": {"Mr. Brightside", "Creep", "Wonderwall", "Hey Jude", "Bohemian Rhapsody"},
		"angry":     {"Break Stuff", "Bodies", "Given Up", "Papercut", "One Step Closer"},
		"focus":     {"Experience", "Clair de Lune", "Gymnopédie", "River Flows", "Nuvole Bianche"},
	}

	artists := []string{"The Weeknd", "Taylor Swift", "Drake", "Billie Eilish", "Dua Lipa", "Arctic Monkeys", "Tame Impala", "Frank Ocean"}

	names := trackNames[vibe.Vibe]
	if len(names) == 0 {
		names = trackNames["happy"]
	}

	for i := 0; i < count && i < len(names); i++ {
		tracks = append(tracks, Track{
			ID:     uuid.New().String(),
			Name:   names[i],
			Artist: artists[rand.Intn(len(artists))],
			Album:  fmt.Sprintf("%s Vibes", strings.Title(vibe.Vibe)),
		})
	}

	return tracks
}

// ─── API Handlers ────────────────────────────────────────────────

func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy", "version": "1.0.0"})
}

func root(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service": "Spotify Playlist Generator",
		"version": "1.0.0",
		"endpoints": gin.H{
			"POST /generate":     "Generate playlist from prompt",
			"GET /playlists":     "List all playlists",
			"GET /playlists/:id": "Get playlist details",
			"GET /analyze":       "Analyze vibe of a prompt",
		},
	})
}

type GenerateRequest struct {
	Prompt string `json:"prompt" binding:"required"`
}

type GenerateResponse struct {
	PlaylistID string  `json:"playlist_id"`
	Vibe       string  `json:"vibe"`
	Tracks     []Track `json:"tracks"`
	TrackCount int     `json:"track_count"`
}

func generatePlaylist(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vibe := analyzeVibe(req.Prompt)
	tracks := generateMockTracks(vibe, 10)

	playlistID := uuid.New().String()

	// Save to database
	_, err := db.Exec("INSERT INTO playlists (id, prompt, track_count) VALUES (?, ?, ?)",
		playlistID, req.Prompt, len(tracks))
	if err != nil {
		log.Printf("Failed to save playlist: %v", err)
	}

	for _, track := range tracks {
		_, err := db.Exec("INSERT INTO tracks (id, playlist_id, name, artist, album) VALUES (?, ?, ?, ?, ?)",
			track.ID, playlistID, track.Name, track.Artist, track.Album)
		if err != nil {
			log.Printf("Failed to save track: %v", err)
		}
	}

	c.JSON(http.StatusOK, GenerateResponse{
		PlaylistID: playlistID,
		Vibe:       vibe.Vibe,
		Tracks:     tracks,
		TrackCount: len(tracks),
	})
}

func listPlaylists(c *gin.Context) {
	rows, err := db.Query("SELECT id, prompt, track_count, created_at FROM playlists ORDER BY created_at DESC LIMIT 20")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var playlists []gin.H
	for rows.Next() {
		var id, prompt string
		var trackCount int
		var createdAt time.Time
		rows.Scan(&id, &prompt, &trackCount, &createdAt)
		playlists = append(playlists, gin.H{
			"id": id, "prompt": prompt, "track_count": trackCount, "created_at": createdAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"playlists": playlists})
}

func getPlaylist(c *gin.Context) {
	id := c.Param("id")

	var prompt string
	var trackCount int
	err := db.QueryRow("SELECT prompt, track_count FROM playlists WHERE id = ?", id).Scan(&prompt, &trackCount)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Playlist not found"})
		return
	}

	rows, err := db.Query("SELECT id, name, artist, album FROM tracks WHERE playlist_id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var tracks []gin.H
	for rows.Next() {
		var trackID, name, artist, album string
		rows.Scan(&trackID, &name, &artist, &album)
		tracks = append(tracks, gin.H{
			"id": trackID, "name": name, "artist": artist, "album": album,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"id": id, "prompt": prompt, "track_count": trackCount, "tracks": tracks,
	})
}

func analyzeHandler(c *gin.Context) {
	prompt := c.Query("prompt")
	if prompt == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "prompt query parameter required"})
		return
	}

	vibe := analyzeVibe(prompt)
	c.JSON(http.StatusOK, vibe)
}

// ─── Main ────────────────────────────────────────────────────────

func main() {
	initDB()
	defer db.Close()

	r := gin.Default()
	r.Use(RateLimit(100, 1000))
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "*")
		c.Header("Access-Control-Allow-Headers", "*")
		c.Next()
	})

	r.GET("/health", health)
	r.GET("/", root)
	r.POST("/generate", generatePlaylist)
	r.GET("/playlists", listPlaylists)
	r.GET("/playlists/:id", getPlaylist)
	r.GET("/analyze", analyzeHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🎵 Spotify Playlist Generator running on :%s", port)
	runServer(&http.Server{Addr: ":" + port, Handler: r})
}

// runServer serves until SIGINT/SIGTERM, then shuts down with a 10s timeout.
func runServer(srv *http.Server) {
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}
