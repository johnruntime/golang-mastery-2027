package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
)

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "hello " + r.PathValue("name")})
	})
	return mux
}

func fetch(client *http.Client, url string) (string, error) {
	res, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", res.StatusCode)
	}
	var body struct{ Message string }
	err = json.NewDecoder(res.Body).Decode(&body)
	return body.Message, err
}

func main() {
	srv := httptest.NewServer(handler()) // for demonstration; real servers use http.Server
	defer srv.Close()

	msg, err := fetch(srv.Client(), srv.URL+"/hello/gopher")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg)
}
