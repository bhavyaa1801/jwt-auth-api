package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/register", RegisterHandler)
	http.HandleFunc("/login", LoginHandler)

	http.HandleFunc("/profile",
		AuthMiddleware(ProfileHandler),
	)

	fmt.Println("Server running on :8080")

	http.ListenAndServe(":8080", nil)
}

