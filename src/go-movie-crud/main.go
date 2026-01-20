package main

import(
	"fmt"
	"log"
	"net/http"
	"strconv"
	"encoding/json"
	"math/rand"
	"github.com/gorilla/mux"
)

type Movie struct {
	ID string `json: "id"`
	Isbn string `json: "isbn"`
	Title string `json:"title"`
	Director *Director `json: "director"`

}

type Director struct {
	FirstName string `json:"firstName"`
	LastName string  `json:"lastName"`
}

var movies []Movie

func getMovies(w http.ResponseWriter,  r *http.Request ){
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)

}

func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	for _, item:= range movies {
		if item.ID == params["id"] {
			json.NewEncoder(w).Encode(item)
			return
		}
		
	}
}

func deleteMovie(w http.ResponseWriter, r *http.Request){
   w.Header().Set("Content-Type", "application/json")	
   params := mux.Vars(r)
   for index , item:= range movies {
	if item.ID == params["id"] {
		movies = append(movies[:index], movies[index+1:]...)
		
	}
	
   }
   json.NewEncoder(w).Encode(movies)
}

func createMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)
    movie.ID = strconv.Itoa ((rand.Intn(10000000)) )
	movies = append(movies, movie)
	json.NewEncoder(w).Encode(movie)
}

func updateMovie(w http.ResponseWriter, r *http.Request){

}
func main() {
	r := mux.NewRouter()
    movies = append(movies, Movie{ID:"1", Isbn:"43673", Title:"movie One", Director: &Director{FirstName:"John", LastName:"Bull"}})
    movies = append(movies, Movie{ID:"2", Isbn:"43678", Title:"movie Two", Director: &Director{FirstName:"Steve", LastName:"Job"}})
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movie/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")
     
	fmt.Printf("Server is running on port 8000")
	log.Fatal(http.ListenAndServe(":8000", r))
}