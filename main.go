package main

import (
	"log"
	"net/http"
	"revision/internal"
)


type application struct{
    dishes internal.DishReader
}


func main(){
     

	dishes := internal.NewDishStore()
     
   
	app := &application{
		dishes: dishes,
	}


	server := http.Server{
		Addr: ":8080",
		Handler: app.router(),
	}


    log.Printf("Server is Running on %s", server.Addr)
	server.ListenAndServe()
}