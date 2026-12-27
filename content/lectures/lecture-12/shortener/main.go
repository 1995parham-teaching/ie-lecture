package main

import (
	"log"
	"net/http"
)

func newMux(store *Store) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		link, ok := store.Visit(r.PathValue("code"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, link.URL, http.StatusFound)
	})
	return mux
}

func main() {
	store := NewStore()
	store.Add("godoc", "https://go.dev/doc")
	log.Fatal(http.ListenAndServe(":8080", newMux(store)))
}
