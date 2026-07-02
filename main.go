package main

import (
	"fmt"
	"net/http"
	"log"
)

func hello (w http.ResponseWriter, req *http.Request) {

	log.Println(" Server is Listening")
	fmt.Fprintf(w, "hello from raunac's http server \n")
}

func header(w http.ResponseWriter, req *http.Request) {

	for name, headers := range req.Header {
		for _, val := range headers {
			fmt.Fprintf(w, "%v : %v \n", name, val)
		}
	}
}


func main () {

	http.HandleFunc("/hello", hello)
	http.HandleFunc("/header", header)



	http.ListenAndServe(":8090", nil)
}