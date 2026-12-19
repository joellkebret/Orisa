package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Construct the backend URL
		port := 8081
		path := r.URL.RequestURI()
		url := fmt.Sprintf("http://localhost:%d%s", port, path)

		// Construct the outgoing request
		req, err := http.NewRequest(r.Method, url, r.Body)
		if err != nil {
			log.Println("construction error:", err)
			http.Error(w, "Failed to construct request", http.StatusInternalServerError)
			return
		}

		// Copy request headers and forward to backend
		req.Header = r.Header.Clone()

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Println("http error:", err)
			http.Error(w, "Backend unavailable", http.StatusBadGateway)
			return
		}

		defer resp.Body.Close()

		// Forward response headers
		for key, values := range resp.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		// Forward response status and body
		w.WriteHeader(resp.StatusCode)

		if _, err := io.Copy(w, resp.Body); err != nil {
			log.Println("response copy error:", err)
		}
	})

	log.Println("Orisa listening on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
