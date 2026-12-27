package main

import (
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	// mux.HandleFunc("/login", userLogin)
	http.ListenAndServe(":8080", mux)
}

// func userLogin(w http.ResponseWriter, r *http.Response) {
// 	data, err := json.NewDecoder(r.Body).Decode("username")
// }
