package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/mohamedkaram400/go-web-scraper/configs"
	"github.com/mohamedkaram400/go-web-scraper/pkg"
)


func main() {
	godotenv.Load()
	config := configs.LoadData()

	router := chi.NewRouter()
	v1Router := chi.NewRouter()
	router.Mount("/v1", v1Router)

	v1Router.Get("/healthyz", pkg.HandlerReadiness)
	v1Router.Get("/error", pkg.HandlerError)

	srv := &http.Server{
		Handler: router,
		Addr: ":" + config.AppPort,
	}
	log.Printf("Server Started at port %v", config.AppPort)
	err := srv.ListenAndServe()
	if err != nil {
		log.Fatal("Error: ", err)
	}
}