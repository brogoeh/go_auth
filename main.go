package main

import (
	"log"
	"net/http"

	"github.com/brogoeh/go_auth/config"
	"github.com/brogoeh/go_auth/controllers/authcontroller"
)

func main() {
	config.ConnectDB()
	http.HandleFunc("/", authcontroller.Index)
	http.HandleFunc("/login", authcontroller.Login)
	http.HandleFunc("/logout", authcontroller.Logout)
	http.HandleFunc("/register", authcontroller.Register)

	log.Print("Server running on port 8080....")
	http.ListenAndServe(":8080", nil)
}
