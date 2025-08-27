package main

import (
	"fmt"
	"io"
	"net/http"
)

func main(){
	http.HandleFunc("/hi",func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("hello world");
		d,err :=io.ReadAll(r.Body);
		if err != nil {
			http.Error(w,"oops",http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w,"hello %s \n",d);
	})
	http.HandleFunc("/bey",func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("sahal %s \n","bey")
	})




	http.ListenAndServe(":4000",nil);
}
