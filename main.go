package main
import (
"fmt"
"net/http"
"os"
)
func main() {
greeting := os.Getenv("MESSAGE")
if greeting == "" {
greeting = "Hello, World!"
}
http.HandleFunc("/", handler(greeting))
port := os.Getenv("PORT")
if port == "" {
port = "8080"
}
fmt.Printf("Listening on port %s...\n", port)
http.ListenAndServe(":"+port, nil)
}

// Handler function to allow testing
func handler(greeting string) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
fmt.Fprintf(w, "%s\n", greeting)
}
}
