package main

import (
	"decoder-api/config"
	"decoder-api/src/handlers"
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func createRouter() *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/", handlers.IndexHandler).Methods("GET")
	router.HandleFunc("/decode", handlers.DecodeStringHandler).Methods("GET")
	router.HandleFunc("/encode", handlers.EncodeStringHandler).Methods("GET")

	return router
}

func main() {
	path := os.Getenv("CONFIG_PATH")
	cfg := config.MustLoad(path)

	router := createRouter()
	fmt.Println("Server started at ", cfg.Http.Address)
	http.ListenAndServe(cfg.Http.Address, router)
}
