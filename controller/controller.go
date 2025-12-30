package controller

import (
	"bytes"
	"math/rand/v2"
	"net/http"
	"proj4/structure"
	"strconv"
	"text/template"
)

var secret, globalMin, globalMax, tentatives int

func RenderTemplate(w http.ResponseWriter, filename string, data interface{}) {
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
func NumberRandom(w http.ResponseWriter, r *http.Request) {
	val1 := r.FormValue("valeur1")
	essaiStr := r.FormValue("essai")

	// ÉTAPE 1 : Initialisation
	if val1 != "" {
		globalMin, _ = strconv.Atoi(val1)
		globalMax, _ = strconv.Atoi(r.FormValue("valeur2"))
		secret = rand.IntN(globalMax-globalMin+1) + globalMin
		tentatives = 0

		// On passe les bornes initiales
		data := structure.PageData{Min: globalMin, Max: globalMax}
		RenderTemplate(w, "nombremystere.html", data)
		return
	}

	// ÉTAPE 2 : Jeu
	data := structure.PageData{Min: globalMin, Max: globalMax}
	if essaiStr != "" {
		essai, _ := strconv.Atoi(essaiStr)
		tentatives++

		if essai < secret {
			data.MsgHint = "C'est plus grand !"
		} else if essai > secret {
			data.MsgHint = "C'est plus petit !"
		} else {
			data.MsgHint = "Bravo ! Vous avez trouvé le nombre."
		}
	}

	data.Count = tentatives
	RenderTemplate(w, "nombremystere.html", data)
}
