package main

import (
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log"
	"log/slog"
	"net/http"
	"os"
)

//go:embed templates
var tmplFolder embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", rootHandler)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}

	log.Printf("Server started in port %s", port)
	err := srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		slog.Error("Server closed")
	} else if err != nil {
		slog.Error("Server Error", slog.Any("error", err))
		os.Exit(1)
	}
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFS(tmplFolder, "templates/root.html")
	if err != nil {
		slog.Error("parsing templates", slog.Any("error", err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		slog.Error("executing template", slog.Any("error", err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
