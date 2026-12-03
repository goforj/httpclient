package httpclient

import "github.com/imroc/req/v3"

// OutputFile streams the response body to a file path.
// @group Download Options
//
// Applies to individual requests only.
// Example: download to file
//
//	c := httpclient.New()
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/bytes/1024", httpclient.OutputFile("/tmp/file.bin"))
//	httpclient.Dump(res) // dumps map[string]any
//	// map[string]interface {}(nil)
func OutputFile(path string) OptionBuilder {
	return OptionBuilder{}.OutputFile(path)
}

func (b OptionBuilder) OutputFile(path string) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		r.SetOutputFile(path)
	}))
}
