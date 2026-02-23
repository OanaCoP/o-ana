package main

import (
	"fmt"
	"net/http"
)

func main() {
	// http.HandleFunc("/", SimpleServer)
	// fmt.Println("Server started on http://localhost:8080")
	// err := http.ListenAndServe(":8080", nil)
	// if err != nil {
	// 	fmt.Println("Error starting the server:", err)
	// }

	initDB()

	go startWorker()

	http.HandleFunc("/jobs", jobsHandler)
	http.HandleFunc("/jobs/", jobsHandler)

	fmt.Println("Server started on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting the server:", err)
	}

}

func SimpleServer(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Good Bye %s", r.URL.Path[1:])
}
