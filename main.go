package main

import (
	"Controller"
	"fmt"
	"net/http"
)

func main() {
	var mux = http.NewServeMux()
	fs := http.FileServer(http.Dir("./assets/"))
	http.Handle("/assets/", http.StripPrefix("/assets/", fs))
	mux.HandleFunc("/", Controller.IndexHandler)
	fmt.Println("server started at localhost:5050")
	http.ListenAndServe(":5050", mux)
}
