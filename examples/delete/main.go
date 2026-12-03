//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// Delete issues a DELETE request using the provided client.
	// It remains available for compatibility; new code can use Client.Delete.

	// Example: typed DELETE
	type DeleteResponse struct {
		URL string `json:"url"`
	}

	c := httpclient.New()
	res, err := httpclient.Delete[DeleteResponse](c, "https://httpbin.org/delete")
	if err != nil {
		return
	}
	httpclient.Dump(res) // dumps DeleteResponse
	// #DeleteResponse {
	//   URL => "https://httpbin.org/delete" #string
	// }
}
