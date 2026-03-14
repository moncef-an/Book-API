package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/moncef-an/book-stor/pkg/route"
)

func main() {
	r := mux.NewRouter()
	route.RegistreBookStor(r)
	http.Handle("/",r)
	log.Fatal(http.ListenAndServe("localhost:9010",r))
}