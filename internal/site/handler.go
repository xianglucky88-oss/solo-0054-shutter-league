package site

import (
	"embed"
	"io/fs"
	"net/http"

	"shutterleague/internal/league"
)

//go:embed web
var files embed.FS

func Handler(game *league.Game) http.Handler {
	web, _ := fs.Sub(files, "web")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/game", func(w http.ResponseWriter, r *http.Request) { send(w, http.StatusOK, game.View()) })
	mux.HandleFunc("GET /api/heats/{heat}", func(w http.ResponseWriter, r *http.Request) {
		status, _ := game.Status(r.PathValue("heat"))
		send(w, http.StatusOK, status)
	})
	mux.HandleFunc("POST /api/actions", actionHandler(game))
	mux.Handle("GET /", http.FileServer(http.FS(web)))
	return mux
}
