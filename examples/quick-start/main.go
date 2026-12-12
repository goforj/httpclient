package main

import (
	"context"
	"fmt"
	"os"

	"goforj.dev/httpclient"
)

// Repository holds the repository name returned by GitHub.
type Repository struct {
	FullName string `json:"full_name"`
}

// main reports command failures to the shell.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run fetches the httpclient repository from the public GitHub API.
func run() error {
	client := httpclient.New()
	repo, err := client.Get[Repository](context.Background(), "https://api.github.com/repos/goforj/httpclient")
	if err != nil {
		return err
	}

	fmt.Println(repo.FullName)
	// goforj/httpclient
	return nil
}
