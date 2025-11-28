package main

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
)

//go:embed views/*
var views embed.FS

var t = template.Must(template.ParseFS(views, "views/*"))

func main() {
	router := http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {

		resp, err := http.Get("https://pokeapi.co/api/v2/pokemon/pichu")

		if err != nil {
			http.Error(w, "Unable to get the pokemon data", http.StatusInternalServerError)
			return
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Unable to get the pokemon data", http.StatusInternalServerError)
			return
		}

		data := Pokemon{}

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			http.Error(w, "Unable to decode the pokemon data", http.StatusInternalServerError)
			return
		}

		// fmt.Println(data)

		if err := t.ExecuteTemplate(w, "index.html", data); err != nil {
			http.Error(w, "Something went wrong", http.StatusInternalServerError)
			return
		}
	})

	router.HandleFunc("POST /poke", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Unable to parse form", http.StatusInternalServerError)
			return
		}

		name := strings.TrimSpace(strings.ToLower(r.FormValue("pokemon")))
		if name == "" {
			http.Error(w, "Pokemon name is required", http.StatusBadRequest)
			return
		}

		resp, err := http.Get("https://pokeapi.co/api/v2/pokemon/" + name)

		if err != nil {
			http.Error(w, "Unable to get the pokemon data", http.StatusInternalServerError)
			return
		}

		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Unable to get the pokemon data", http.StatusInternalServerError)
			return
		}

		defer resp.Body.Close()

		data := Pokemon{}

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			http.Error(w, "Unable to decode the pokemon data", http.StatusInternalServerError)
			return
		}

		if err := t.ExecuteTemplate(w, "response.html", data); err != nil {
			http.Error(w, "Something went wrong", http.StatusInternalServerError)
			return
		}
	})

	server := http.Server{
		Addr:    ":3000",
		Handler: router,
	}

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
