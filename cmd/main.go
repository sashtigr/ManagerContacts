package main

import (
	"ManagerContacts/app"
	make "ManagerContacts/controllers"
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
	"os"
)

func main() {

	router := mux.NewRouter()
	router.Use(app.JwtAuthentication)
	router.HandleFunc("/api/user/new",
		make.CreateAccount).Methods("POST")
	router.HandleFunc("/api/me/contacts",
		make.GetContactsFor).Methods("GET")
	router.HandleFunc("/api/user/login",
		make.Authenticate).Methods("POST")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println(port)

	err := http.ListenAndServe(":"+port, router)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(make.Sum(5, 1))
}
