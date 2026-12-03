package main

import (
	"context"
	"fmt"
	"log"

	"github.com/goforj/httpclient"
)

// Repository holds the repository name returned by GitHub.
type Repository struct {
	FullName string `json:"full_name"`
}

// main fetches the httpclient repository from the public GitHub API.
func main() {
	client := httpclient.New()
	repo, err := client.Get[Repository](context.Background(), "https://api.github.com/repos/goforj/httpclient")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(repo.FullName)
	// goforj/httpclient
}
