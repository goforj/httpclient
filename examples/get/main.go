//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// Get issues a GET request using the provided client.
	// It remains available for compatibility; new code can use Client.Get.

	// Example: bind to a struct
	type GetResponse struct {
		URL string `json:"url"`
	}

	c := httpclient.New()
	res, _ := httpclient.Get[GetResponse](c, "https://httpbin.org/get")
	httpclient.Dump(res)
	// #GetResponse {
	//   URL => "https://httpbin.org/get" #string
	// }

	// Example: bind to a string body
	resString, _ := httpclient.Get[string](c, "https://httpbin.org/uuid")
	println(resString) // dumps string
	// {
	//   "uuid": "becbda6d-9950-4966-ae23-0369617ba065"
	// }
}
