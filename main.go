package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type URL struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"original_url"`
	ShortURL     string    `json:"short_url"`
	CreationDate time.Time `json:"creation_date"`
}

/*
d18234-->{
	ID:          "d18234",
	OriginalURL: "https://example.com/long-url",
	ShortURL:    "d18234",
	CreationDate: time.Now(),
}
*/

var urlDB = make(map[string]URL) //in memory database hai, isme ek short url ke saath complete structure store krenge like

func generateShortURL(OriginalURL string) string {
	hasher := md5.New() //it will do give you a short hash url for your original url(hashing algorithm bade se string ko hash form mein convert krke de dega)

	hasher.Write([]byte(OriginalURL))

	data := hasher.Sum(nil) //jo bhi hash ayaa uska sum nikaalenge and data mein store kraa rhe hai

	hash := hex.EncodeToString(data)

	return hash[:8] //short url of length 8 size
}

func createURL(OriginalURL string) string {
	shortURL := generateShortURL(OriginalURL)
	id := shortURL //id and short url same rkh rhe hai
	urlDB[id] = URL{
		ID:           id,
		OriginalURL:  OriginalURL,
		ShortURL:     shortURL,
		CreationDate: time.Now(),
	}

	return shortURL
}

func getURL(id string) (URL, error) {
	url, ok := urlDB[id]

	if !ok {
		return URL{}, errors.New("URL not found")
	}

	return url, nil
}

func shortURLHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)

	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	shortURL_ := createURL(data.URL)

	//fmt.Fprintf(w, shortURL)  //isse hmme direct shorturl mil jaayega but we want ki bdhiya format mein aaye data toh voh dekhte hai
	response := struct {
		ShortURL string `json:"short_url"`
	}{ShortURL: shortURL_}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func RootPageURL(w http.ResponseWriter, r *http.Request) {
	// fmt.Println("Request received:", r.Method, r.URL.Path)
	fmt.Fprintf(w, "Hello World!")
}

func redirectURLHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/redirect/"):]
	url, err := getURL(id)

	if err != nil {
		http.Error(w, "Invalid Request", http.StatusNotFound)
	}

	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func main() {
	// fmt.Println("starting url shortner")
	// OriginalURL := "https://example.com/long-url"
	// generateShortURL(OriginalURL)

	//register the handle function to handle all the requests to the root url ("/")
	http.HandleFunc("/", RootPageURL)
	http.HandleFunc("/shorten", shortURLHandler) //jab bhi koi /shorten pe request aayegi to shortURLHandler function call hoga
	http.HandleFunc("/redirect/", redirectURLHandler)
	//start the http server
	fmt.Println("Starting HTTP server on :3000")
	err := http.ListenAndServe(":3000", nil)

	if err != nil {
		fmt.Println("Error on starting the server", err)
	}
}
