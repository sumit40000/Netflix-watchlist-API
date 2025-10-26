package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	model "github.com/sumit40000/mongoapi/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const connectionString = "mongodb+srv://sumitvishwakarma:Sumit6000@cluster0.zgg1fk8.mongodb.net/?appName=Cluster0"
const dbName = "netflix"
const colName = "watchlist"

// most immportant
var collection *mongo.Collection

//connect with mongodb

func init() {

	//Client option
	clientOPtion := options.Client().ApplyURI(connectionString)
	//connect to mongodb
	client, err := mongo.Connect(context.TODO(), clientOPtion)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("mongodb connection success")
	collection = client.Database(dbName).Collection(colName)

	//collection instance ready
	fmt.Println("collection instance ready")
}

// MONGODB helpers	 - file

// insert one record 
func InsertOneMovie(movie model.Netflix){
	inserted , err :=	collection.InsertOne(context.Background(), movie)
	if err != nil{
		log.Fatal(err)
	}
	fmt.Println("Inserted one movie in DB with id :",inserted.InsertedID)
}

// update one record 
func UpdateOneMovie(movieID string){
	id, err := primitive.ObjectIDFromHex(movieID)
	if err != nil{
		log.Fatal(err)
	}
	filter := bson.M{"_id" : id}
	update := bson.M{"$set":bson.M{"watched": true}}

	result, err := collection.UpdateOne(context.Background(),filter,update)
	if err!= nil{
		log.Fatal(err)
	}
	fmt.Println("modified count", result.ModifiedCount)
}

// delete one record 
func DeleteOneRecord(movieID string){
	id , err := primitive.ObjectIDFromHex(movieID)
	if err!= nil{
		log.Fatal(err)
	}
	filter := bson.M{"_id":id}
	result, err := collection.DeleteOne(context.Background(), filter)
	if err!= nil{
		log.Fatal(err)
	}
	fmt.Println("movie deleted with delete count :", result)
}

//delete all record 
func DeleteAllMovies() int64 {
    result, err := collection.DeleteMany(context.Background(), bson.D{{}})
    if err != nil {
        log.Fatalf("Error deleting all movies: %v", err)  // Improved error logging
        return 0
    }
    fmt.Println("Deleted all movies with delete count:", result.DeletedCount)
    return result.DeletedCount
}


//get all records
func GetAllMovies() []primitive.M{
	cursor, err := collection.Find(context.Background(),bson.D{{}})
	if err != nil{
		log.Fatal(err)
	}
	 
	var movies []primitive.M

	 for cursor.Next(context.Background()){
		var movie bson.M

		err := cursor.Decode(&movie)
		if err != nil{
			log.Fatal(err)
		}
		movies = append(movies, movie)
	 }
	 defer cursor.Close(context.Background())
	 fmt.Println("all movies in the database")
	 return  movies
}

//Actual controllers -file

func GetMyAllMovies(w http.ResponseWriter, r *http.Request){
	w.Header().Set("content-type", "application/x-www-form-urlencode")
	allMovies := GetAllMovies()

	json.NewEncoder(w).Encode(allMovies)
}

func CreateMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("content-type", "application/x-www-form-urlencode")
	w.Header().Set("Access-Control-Allow-Methods","POST")

	var movie model.Netflix

	err := json.NewDecoder(r.Body).Decode(&movie)
	if err!= nil{
		log.Fatal(err)
	}
	InsertOneMovie(movie)
	json.NewEncoder(w).Encode("Movie added to database")
}

func MarkAsWatched(w http.ResponseWriter, r *http.Request){
	w.Header().Set("content-type", "application/x-www-form-urlencode")
	w.Header().Set("Access-Control-Allow-Methods","PUT")

	params := mux.Vars(r)
	UpdateOneMovie(params["id"])
	json.NewEncoder(w).Encode("movie updated successfull")
}

func DeleteOneMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("content-type", "application/x-www-form-urlencode")
	w.Header().Set("Access-Control-Allow-Methods","DELETE")
	params := mux.Vars(r)
	DeleteOneRecord(params["id"])
	json.NewEncoder(w).Encode("Deleted the movie successfully")
}

func DeleteMyAllMovies(w http.ResponseWriter, r *http.Request){
	w.Header().Set("content-type", "application/x-www-form-urlencode")
	w.Header().Set("Access-Control-Allow-Methods","DELETE")
	count := DeleteAllMovies()
	json.NewEncoder(w).Encode(map[string]int64{
		"number of movies deleted" : count,
	})
}