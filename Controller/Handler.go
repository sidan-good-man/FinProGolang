package Controller

import (
	"net/http"
	"path"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		var pathFile = path.Join("layout", "landing.html")
		http.ServeFile(w, r, pathFile)
	}
}
