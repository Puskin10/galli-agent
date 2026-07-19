package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"github.com/Puskin10/Galli-Agent/backend/internal/api/handler"
	"github.com/Puskin10/Galli-Agent/backend/internal/app"
)

func New(
	application *app.App,
) http.Handler {

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173",                   // Local Vite frontend
			"https://galli-agent-frontend.vercel.app", // Production frontend
		},
		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			"X-CSRF-Token",
		},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	deliveryHandler := handler.NewDeliveryHandler(
		application,
	)

	r.Post(
		"/api/v1/delivery/analyse",
		deliveryHandler.AnalyseDelivery,
	)

	return r
}