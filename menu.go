package main

import (
	"net/http"
)

func (app *application) listDishes(w http.ResponseWriter, r *http.Request){
	var value, err = app.dishes.All()

	if err != nil{
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, value)
}