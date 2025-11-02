package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type API struct {
	Addr      string
	TargetUrl string
}

//go:embed frontend/dist/*
var embeddedFiles embed.FS

func main() {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Development: proxy requests to frontend dev server
	// Production: Serve embedded files
	if os.Getenv("APP_ENV") == "development" {
		api := &API{
			Addr:      ":8080",
			TargetUrl: "http://localhost:5173",
		}
		r.HandleFunc("/*", api.ReverseProxyHandler)
		//	r.Handle("/*", http.StripPrefix("/", http.FileServer(http.Dir("./frontend/dist"))))
	} else {
		// production handle embedded FS
		staticFs, err := fs.Sub(embeddedFiles, "frontend/dist")
		// Handle the err
		if err != nil {
			log.Fatal(err)
		}
		r.Handle("/*", http.StripPrefix("/", http.FileServer(http.FS(staticFs))))
		// Serve React built app
		//r.Handle("/*", serveStaticFiles())
	}
	// r.HandleFunc("/*", api.ReverseProxyHandler)

	// API routes
	r.Route("/api", func(r chi.Router) {
		r.Get("/message", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"message": "Hello from Go Api!"}`))
		})

	})
	// WEB routes
	r.Route("/web", func(r chi.Router) {
		// Health check
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("OK"))
		})
		r.Get("/message", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<h1>Hello from Go Web Route!</h1>`))
		})
	})

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}

// func serveStaticFiles() http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		// For SPA, always serve index.html for non-API routes
// 		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
// 			// if os.Getenv("APP_ENV") == "development" {
// 			// 	http.ServeFile(w, r, "./frontend/dist"+r.URL.Path)
// 			// 	return
// 			// } else {
// 			staticFs, err := fs.Sub(embeddedFiles, "frontend/dist")
// 			// Handle the err
// 			if err != nil {
// 				log.Fatal(err)
// 			}
// 			// Try to serve static file
// 			fs := http.FileServer(http.FS(staticFs))
// 			fs.ServeHTTP(w, r)
// 			return
// 			//}
// 		}

// 		// Serve index.html for root path
// 		// if os.Getenv("APP_ENV") == "development" {
// 		// 	http.ServeFile(w, r, "./frontend/dist/index.html")
// 		// } else {
// 		indexHTML, err := embeddedFiles.ReadFile("frontend/dist/index.html")
// 		if err != nil {
// 			http.Error(w, "Not found", 404)
// 			return
// 		}
// 		w.Header().Set("Content-Type", "text/html")
// 		w.Write(indexHTML)
// 		// }
// 	})
// }

// For development with `npm run dev“
func (app *API) ReverseProxyHandler(
	w http.ResponseWriter, r *http.Request) {
	target, err := url.Parse(app.TargetUrl)
	if err != nil {
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	r.Host = target.Host
	proxy.ServeHTTP(w, r)
}
