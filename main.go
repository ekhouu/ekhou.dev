package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"

	"ekhou.dev/db"
	"github.com/jmoiron/sqlx"
)

var (
	database  *sqlx.DB
	templates map[string]*template.Template
)

func loadTemplates() {
	base := "templates/base.html"
	templates = map[string]*template.Template{
		"me":            template.Must(template.ParseFiles(base, "templates/me.html")),
		"projects":      template.Must(template.ParseFiles(base, "templates/projects.html")),
		"writing":       template.Must(template.ParseFiles(base, "templates/writing.html")),
		"miscellaneous": template.Must(template.ParseFiles(base, "templates/miscellaneous.html")),
	}
}

func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func render(w http.ResponseWriter, name string, data any) {
	t := templates[name]
	if t == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	t.Execute(w, data)
}

func renderPartial(w http.ResponseWriter, name string, data any) {
	t := templates[name]
	if t == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	t.ExecuteTemplate(w, "content", data)
}

func handlePage(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		path = "me"
	}

	data := map[string]any{"Page": path}

	if path == "projects" {
		var projects []db.Project
		database.Select(&projects, "SELECT * FROM projects ORDER BY id DESC")
		data["Projects"] = projects
	}

	if isHTMX(r) {
		renderPartial(w, path, data)
	} else {
		render(w, path, data)
	}
}

func main() {
	var err error
	database, err = db.Open("ekhou.db")
	if err != nil {
		log.Fatal(err)
	}

	loadTemplates()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", handlePage)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
