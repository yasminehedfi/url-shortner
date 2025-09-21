package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/mux"
)

// URLMapping represents a short URL and its corresponding long URL
type URLMapping struct {
	ShortCode string `json:"short_code"`
	LongURL   string `json:"long_url"`
}

// urlStore is a global in-memory map to store short code (key) to long URL (value) mappings
var urlStore = make(map[string]string)

// generateShortCode creates a random 6-character short code
func generateShortCode() (string, error) {
	bytes := make([]byte, 6)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	code := base64.URLEncoding.EncodeToString(bytes)[:6]
	return code, nil
}

// isValidURL checks if a URL is valid and starts with http:// or https://
func isValidURL(input string) bool {
	_, err := url.ParseRequestURI(input)
	return err == nil && (strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://"))
}

// homePage serves an HTML form for users to input URLs
func homePage(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>URL Shortener</title>
		<style>
			body { font-family: Arial, sans-serif; margin: 40px; }
			input[type="url"] { width: 300px; padding: 5px; }
			input[type="submit"] { padding: 5px 10px; }
			.result { margin-top: 20px; }
		</style>
	</head>
	<body>
		<h2>URL Shortener</h2>
		<form method="POST" action="/shorten">
			<input type="url" name="long_url" placeholder="Enter long URL" required>
			<input type="submit" value="Shorten">
		</form>
	</body>
	</html>`
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

// shortenURL handles POST requests to create short URLs from long URLs
func shortenURL(w http.ResponseWriter, r *http.Request) {
	var input struct {
		LongURL string `json:"long_url"`
	}

	if r.Header.Get("Content-Type") == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, `{"error": "Invalid input"}`, http.StatusBadRequest)
			return
		}
	} else {
		w.Header().Set("Content-Type", "text/html")
		r.ParseForm()
		input.LongURL = r.FormValue("long_url")
	}

	if !isValidURL(input.LongURL) {
		if r.Header.Get("Content-Type") == "application/json" {
			http.Error(w, `{"error": "Invalid URL"}`, http.StatusBadRequest)
			return
		}
		// For form submissions, return the form with an error message
		fmt.Fprint(w, `
			<!DOCTYPE html>
			<html>
			<head>
				<title>URL Shortener</title>
				<style>
					body { font-family: Arial, sans-serif; margin: 40px; }
					input[type="url"] { width: 300px; padding: 5px; }
					input[type="submit"] { padding: 5px 10px; }
					.error { color: red; margin-top: 20px; }
				</style>
			</head>
			<body>
				<h2>URL Shortener</h2>
				<form method="POST" action="/shorten">
					<input type="url" name="long_url" placeholder="Enter long URL" required>
					<input type="submit" value="Shorten">
				</form>
				<p class="error">Invalid URL. Please enter a valid URL starting with http:// or https://.</p>
			</body>
			</html>`)
		return
	}

	// Check if URL already exists
	for shortCode, longURL := range urlStore {
		if longURL == input.LongURL {
			response := URLMapping{ShortCode: shortCode, LongURL: longURL}
			if r.Header.Get("Content-Type") != "application/json" {
				fmt.Fprintf(w, `
					<!DOCTYPE html>
					<html>
					<head>
						<title>URL Shortener</title>
						<style>
							body { font-family: Arial, sans-serif; margin: 40px; }
							input[type="url"] { width: 300px; padding: 5px; }
							input[type="submit"] { padding: 5px 10px; }
							.result { margin-top: 20px; }
						</style>
					</head>
					<body>
						<h2>URL Shortener</h2>
						<form method="POST" action="/shorten">
							<input type="url" name="long_url" placeholder="Enter long URL" required>
							<input type="submit" value="Shorten">
						</form>
						<p class="result">Short URL: <a href="/%s">http://localhost:8080/%s</a></p>
					</body>
					</html>`, shortCode, shortCode)
				return
			}
			json.NewEncoder(w).Encode(response)
			return
		}
	}

	// Generate new short code
	var shortCode string
	for {
		code, err := generateShortCode()
		if err != nil {
			if r.Header.Get("Content-Type") == "application/json" {
				http.Error(w, `{"error": "Failed to generate short code"}`, http.StatusInternalServerError)
				return
			}
			fmt.Fprint(w, `
				<!DOCTYPE html>
				<html>
				<head>
					<title>URL Shortener</title>
					<style>
						body { font-family: Arial, sans-serif; margin: 40px; }
						input[type="url"] { width: 300px; padding: 5px; }
						input[type="submit"] { padding: 5px 10px; }
						.error { color: red; margin-top: 20px; }
					</style>
				</head>
				<body>
					<h2>URL Shortener</h2>
					<form method="POST" action="/shorten">
						<input type="url" name="long_url" placeholder="Enter long URL" required>
						<input type="submit" value="Shorten">
					</form>
					<p class="error">Failed to generate short code. Please try again.</p>
				</body>
				</html>`)
			return
		}
		if _, exists := urlStore[code]; !exists {
			shortCode = code
			break
		}
	}

	// Store new URL
	urlStore[shortCode] = input.LongURL
	response := URLMapping{ShortCode: shortCode, LongURL: input.LongURL}

	if r.Header.Get("Content-Type") != "application/json" {
		fmt.Fprintf(w, `
			<!DOCTYPE html>
			<html>
			<head>
				<title>URL Shortener</title>
				<style>
					body { font-family: Arial, sans-serif; margin: 40px; }
					input[type="url"] { width: 300px; padding: 5px; }
					input[type="submit"] { padding: 5px 10px; }
					.result { margin-top: 20px; }
				</style>
			</head>
			<body>
				<h2>URL Shortener</h2>
				<form method="POST" action="/shorten">
					<input type="url" name="long_url" placeholder="Enter long URL" required>
					<input type="submit" value="Shorten">
				</form>
				<p class="result">Short URL: <a href="/%s">http://localhost:8080/%s</a></p>
			</body>
			</html>`, shortCode, shortCode)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// redirectURL redirects a short code to its original long URL
func redirectURL(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	shortCode := vars["code"]
	longURL, exists := urlStore[shortCode]
	if !exists {
		http.Error(w, `{"error": "Short URL not found"}`, http.StatusNotFound)
		return
	}
	http.Redirect(w, r, longURL, http.StatusMovedPermanently)
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", homePage).Methods("GET")
	r.HandleFunc("/shorten", shortenURL).Methods("POST")
	r.HandleFunc("/{code}", redirectURL).Methods("GET")
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
