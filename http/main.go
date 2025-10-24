package main

import "net/http"

type api struct {
	addr string
}

// Implementing a simple routing logic with the handler interface from the http package
// func (s *api) ServeHTTP(w http.ResponseWriter, r *http.Request) {
// 	switch r.Method {
// 	case http.MethodGet:
// 		switch r.URL.Path {
// 		case "/":
// 			w.Write([]byte("index page"))
// 			return
// 		case "/users":
// 			w.Write([]byte("users page"))
// 			return
// 		}
// 	default:
// 		w.Write([]byte("404 page"))
// 		return
// 	}
// }

func (a *api) createUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("User Created!\n"))
}

func (a *api) getUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Users list..."))
}

func main() {
	api := &api{addr: ":8080"}

	// mux is a router (ServeMux)
	mux := http.NewServeMux()

	srv := &http.Server{
		Addr:    api.addr,
		Handler: mux,
	}

	mux.HandleFunc("GET /showUsers", api.getUsersHandler)
	mux.HandleFunc("POST /users", api.createUsersHandler)

	srv.ListenAndServe()
}
