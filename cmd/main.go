package main

import (
	"log"
	"net/http"

	"bms.com/pkg/config"
	"bms.com/pkg/container"
	"bms.com/pkg/router"
)

func main() {
	cfg := config.Load()
	app := container.NewAppContainer(cfg)

	r := router.SetupRouter(app)

	log.Println("Server running on :8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}
