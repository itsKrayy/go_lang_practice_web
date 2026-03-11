package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/itsKrayy/go_practice_web/routes"
)

func main() {
	// fmt.Println("Hello World!")
	// http.HandleFunc("/", handler)
	// log.Fatal(http.ListenAndServe(":8080", nil))

	// routes.HelloWorld();
	router := http.NewServeMux()

	server := http.Server{
		Addr:    ":3000",
		Handler: router,
	}

	routes.SetRoutes(router)

	fmt.Printf("Server is up and running!\n")

	log.Fatal(server.ListenAndServeTLS("cert.pem", "key.pem"))

	// log.Fatal(server.ListenAndServe())

}

// func handler(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprint(w, "Hello World!")
// }
