package main

import (
	"encoding/json"
	"log"
	"net/http"
)


func writeJSON(w http.ResponseWriter, status int, data any){

	var res, error = json.Marshal(data)

	if error != nil {
		log.Println("Failed to Parse")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
		return
	}
	w.WriteHeader(status)
	w.Write([]byte(res))
}

func writeError(w http.ResponseWriter, status int, msg string){
	writeJSON(w, status, msg)
}