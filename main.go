package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
)

//go:embed views/*
var views embed.FS

var t = template.Must(template.ParseFS(views, "views/*"))

func main() {
	router := http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {

		resp, err := http.Get("https://pokeapi.co/api/v2/pokemon/pichu")

		data := Pokemon{}

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			http.Error(w, "Unable to decode the pokemon data", http.StatusInternalServerError)
		}

		if err != nil {
			http.Error(w, "Unable to get the pokemon data", http.StatusInternalServerError)
		}

		fmt.Println(data)

		if err := t.ExecuteTemplate(w, "index.html", data); err != nil {
			http.Error(w, "Something went wrong", http.StatusInternalServerError)
		}
	})

	server := http.Server{
		Addr:    ":3000",
		Handler: router,
	}

	server.ListenAndServe()
}
