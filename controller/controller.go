package controller

import (
	"bytes"
	"net/http"
	"proj4/structure"
	"text/template"
)

func RenderTemplate(w http.ResponseWriter, filename string, data interface{}) {
	// Analyse et rend le template spécifié
	tmpl := template.Must(template.ParseFiles("template/" + filename))
	buf := new(bytes.Buffer)
	if err := tmpl.Execute(buf, data); err != nil {
		http.Error(w, "error rendering template", http.StatusInternalServerError)
		return
	}
	w.Write(buf.Bytes())
}

func Home(w http.ResponseWriter, r *http.Request) {
	data := structure.PageData{}
	RenderTemplate(w, "home.html", data)
}
func Quiz(w http.ResponseWriter, r *http.Request) {
	data := structure.PageData{}
	RenderTemplate(w, "home.html", data)
}
