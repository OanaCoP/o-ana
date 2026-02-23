package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"jobbersjob"
	"jobbersjob/db/inmemory"
	"jobbersjob/db/sqlite"
)

func main() {
	storeType := os.Getenv("STORE_TYPE")

	var store jobbersjob.Store
	var err error

	switch storeType {
	case "inmemory":
		store = inmemory.New()
	default:
		store, err = sqlite.New()
		if err != nil {
			log.Fatal(err)
		}
	}

	go StartWorker(store)

	http.HandleFunc("/jobs", jobsHandler(store))
	http.HandleFunc("/jobs/", jobsHandler(store))

	fmt.Println("Server started on http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting the server:", err)
	}

}

func SimpleServer(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Good Bye %s", r.URL.Path[1:])
}
