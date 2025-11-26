package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/halldorstefans/tala/internal/auth"
	"github.com/halldorstefans/tala/internal/config"
	"github.com/halldorstefans/tala/internal/handlers"
)

// setupRoutes configures the HTTP routes
func SetupRoutes(cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Server.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Public routes
	r.Post("/login", handlers.LoginUser)
	r.Post("/register", handlers.CreateUser)

	// API routes (protected)
	r.Group(func(r chi.Router) {
		r.Use(auth.JWTAuthMiddleware)
		// API routes
		r.Route("/vehicles", func(r chi.Router) {
			r.Get("/", handlers.GetVehicles)
			r.Post("/", handlers.CreateVehicle)
			r.Get("/{vehicleID}", handlers.GetVehicleByID)
			r.Put("/{vehicleID}", handlers.UpdateVehicle)
			r.Delete("/{vehicleID}", handlers.DeleteVehicle)

			r.Post("/{vehicleID}/photos", handlers.UploadVehicleImage)

			// Jobs nested under vehicles
			r.Route("/{vehicleID}/jobs", func(r chi.Router) {
				r.Get("/", handlers.GetJobs)
				r.Post("/", handlers.CreateJob)
				r.Get("/{jobID}", handlers.GetJobByID)
				r.Put("/{jobID}", handlers.UpdateJob)
				r.Delete("/{jobID}", handlers.DeleteJob)

				r.Get("/{jobID}/photos", handlers.GetJobPhotos)
				r.Post("/{jobID}/photos", handlers.UploadJobPhoto)
				r.Delete("/{jobID}/photos/{photoID}", handlers.DeleteJobPhoto)
			})
		})

		r.Route("/users", func(r chi.Router) {
			r.Get("/{userID}", handlers.GetUserByID)
			r.Put("/{userID}", handlers.UpdateUser)
			r.Delete("/{userID}", handlers.DeleteUser)
			//TODO; Add refresh token logic?
		})
	})
	r.Handle("/uploads/*", http.StripPrefix("/uploads/",
		http.FileServer(http.Dir("./uploads"))))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	return r
}
