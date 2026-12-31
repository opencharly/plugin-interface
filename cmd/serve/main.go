// Command serve runs the plugin as a file of its own, on the descriptors core hands it.
package main

import (
	netinterface "github.com/opencharly/plugin-interface"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(netinterface.NewServer()) }
