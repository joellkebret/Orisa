package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	// handle any http request going through Orisa
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// Get a copy of the request from CURL
		port := 8081
		path := r.URL.RequestURI()
		url := fmt.Sprintf("http://localhost:%d%s", port, path)

		req, err := http.NewRequest(r.Method, url, r.Body)
		if err != nil {
			log.Println("construction error: ", err)
		}

		// Copy r's headers into req and send to backend
		req.Header = r.Header.Clone()

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, "Failed to create request", http.StatusInternalServerError)
			return
		}

		defer resp.Body.Close()

		// Copy response headers
		for key, values := range resp.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		// Forward the status code
		w.WriteHeader(resp.StatusCode)

		// Forward the response body
		if _, err := io.Copy(w, resp.Body); err != nil {
			log.Println("Error copying response:", err)
		}
	})

	log.Println("Orisa listening on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
