package httpclient

import "github.com/goforj/godump"

var dumpDumper = godump.NewDumper(godump.WithoutHeader())

// Dump prints values using the bundled godump formatter.
// @group Debugging
//
// Example: dump a response
//
//	res, _ := httpclient.Get[map[string]any](context.Background(), httpclient.Default(), "https://httpbin.org/uuid")
//	httpclient.Dump(res)
//	// #map[string]interface {} {
//	//   uuid => "<uuid>" #string
//	// }
func Dump(values ...any) {
	dumpDumper.Dump(values...)
}
