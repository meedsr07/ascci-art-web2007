package functions

import (
	"fmt"
	"log" // It is used to display errors in an organized manner and to stop the program when an error occurs.
	"net/http"// net/http package imported to create the web server
)

type Artstr struct {
	text  string
	style string
	Art   string
}
/* the function that launches the web server and handles 
 requests and responses */
func HostLauncher() {
// créé variable Art of type Artstr here to hold the text, style, and generated art
	var Art Artstr
	// http.Dir("page") == Specify the location of the file folder that the HTTP server will serve to users.
	// http.FileServer creates a file server .When receiving HTTP requests, it sends the files located in the page folder to the browser.
	fs := http.FileServer(http.Dir("page"))
	// http.Handle("/", http.StripPrefix("/", fs)) == This line sets up a route for the root URL ("/") of the web server.
	// It uses http.StripPrefix to remove the leading "/" from the URL path before passing it to the file server (fs).
	// This ensures that requests to the root URL are correctly routed to the file server, allowing it to serve files from the "page" directory.
	http.Handle("/", http.StripPrefix("/", fs))

	http.HandleFunc("/ascii-art", ArtHandler(Art))
	fmt.Println("Starting server on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}