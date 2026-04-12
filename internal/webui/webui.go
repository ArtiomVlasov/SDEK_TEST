package webui

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static/* static/assets/*
var embeddedFiles embed.FS

func Index(w http.ResponseWriter, r *http.Request) {
	data, err := embeddedFiles.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "failed to load index page", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func Assets() http.Handler {
	subFS, err := fs.Sub(embeddedFiles, "static")
	if err != nil {
		return http.NotFoundHandler()
	}

	return http.FileServer(http.FS(subFS))
}
