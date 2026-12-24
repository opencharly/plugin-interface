package netinterface

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesANameAndWhatTheInterfaceHas(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#InterfaceCheck": {
		`{"name":"lo"}`:                              true,
		`{"name":"br-lan","present":false}`:          true,
		`{"name":"lo","mtu":{"ge":1500}}`:            true,
		`{"name":"lo","address":{"equals":"::1"}}`:   true,
		`{"name":"lo","address":[{"equals":"::1"}]}`: true,
		`{"name":"lo","address":"::1"}`:              false,
		`{"name":"lo","mtu":1500}`:                   false,
		`{"name":"eth0.10"}`:                         true,
		`{"name":""}`:                                false,
		`{"mtu":{"ge":1500}}`:                        false,
		`"lo"`:                                       false,
		`{"name":"lo","phase":"ready"}`:              false,
		`{"interface":{"name":"lo"}}`:                false,
	}})
}
