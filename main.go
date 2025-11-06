package main

import (
	"crypto/tls"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

type ResultData struct {
	Result string
	Safe   bool
}

func main() {
	// Siapkan template
	tmpl := template.Must(template.ParseFiles("assets/index.html"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl.Execute(w, nil)
	})

	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		url := r.FormValue("url")
		if !strings.HasPrefix(url, "http") {
			url = "https://" + url
		}

		client := http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
			},
		}

		resp, err := client.Get(url)
		data := ResultData{}

		if err != nil {
			data.Result = fmt.Sprintf("URL %s tidak dapat diakses atau tidak aman.", url)
			data.Safe = false
			tmpl.Execute(w, data)
			return
		}
		defer resp.Body.Close()

		// Analisis sederhana berdasarkan status code dan protokol
		if resp.TLS != nil && resp.StatusCode == 200 {
			data.Result = fmt.Sprintf("URL %s aman dan menggunakan HTTPS valid.", url)
			data.Safe = true
		} else {
			data.Result = fmt.Sprintf("URL %s tidak aman atau tidak menggunakan HTTPS.", url)
			data.Safe = false
		}

		tmpl.Execute(w, data)
	})

	fmt.Println("Server berjalan di http://localhost:8080 ...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
