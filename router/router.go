package router

import (
	
	"net/http"

	"github.com/gorilla/mux"
	"github.com/sumit40000/mongoapi/controller"
)

func Router() *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/",func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("<h1>Welcome to Movie API</h1>"))
	}).Methods("GET")
	router.HandleFunc("/api/movies", controller.GetMyAllMovies).Methods("GET")
	router.HandleFunc("/api/movies/createonemovie", controller.CreateMovie).Methods("POST")
	router.HandleFunc("/api/movies/{id}",controller.MarkAsWatched).Methods("PUT")
	router.HandleFunc("/api/movies/{id}",controller.DeleteOneMovie).Methods("DELETE")
	router.HandleFunc("/api/deleteallmovies",controller.DeleteMyAllMovies).Methods("DELETE")
	

	return router
}