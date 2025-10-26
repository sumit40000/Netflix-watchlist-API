package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sumit40000/mongoapi/router"
)

func StartServer(){
	 r:= router.Router()
	err:= http.ListenAndServe(":4000",r)
	if err!= nil{
		log.Fatal(err)
	}
	

}


func main() {
	fmt.Println("Mongodb API")
	
	fmt.Println("Server is getting Started...")
	fmt.Println("listening on port 4000") 
    StartServer()
	
	
}