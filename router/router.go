package router

import (
	"net/http"
	"proj4/controller"
)

// CETTE FONCTION INITIALISE UN SERVEUR MUX, CONFIGURE LES ROUTES ET LES FICHIERS STATIQUES ET LE RETOURNE
func New() *http.ServeMux {
	mux := http.NewServeMux()

	//------------------- ROUTES -----------------------
	mux.HandleFunc("/home", controller.Home)
	mux.HandleFunc("/nombremystere", controller.NumberRandom)
	//--------------------------------------------------
	//-------------------- CSS -------------------------
	fileServer := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))
	//--------------------------------------------------
	return mux
}
