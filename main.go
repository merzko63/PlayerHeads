package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

var headsTmpl = template.Must(template.ParseFiles("templates/heads.html"))

func main() {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", headsPageHandler)
	mux.HandleFunc("/avatar", headsAvatarHandler)
	mux.HandleFunc("/heads/list", headsListHandler)

	fmt.Println("Heads server on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func headsPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := headsTmpl.ExecuteTemplate(w, "heads.html", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
