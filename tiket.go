package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"tiket"
)

func checkerr(err error) {
	if err != nil {
		panic(err.Error())
	} else {
		//
	}
}

func showAllTiket(w http.ResponseWriter, r *http.Request) {
	showData := tiket.SelectAllTiket()
	jsonData, err := json.Marshal(showData)

	checkerr(err)
	w.Header().Set("Content-Type", "application/json")

	io.WriteString(w, string(jsonData))
}

func showATiket(w http.ResponseWriter, r *http.Request) {
	idTemp := r.FormValue("idTiket")

	idTiket, errID := strconv.Atoi(idTemp)
	checkerr(errID)

	showTiket := tiket.SelectATiket(idTiket)

	jsonData, err := json.Marshal(showTiket)
	checkerr(err)

	w.Header().Set("Content-Type", "application/json")

	io.WriteString(w, string(jsonData))
}
