package netinterface

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

type check = map[string]any

func TestThePluginSeesTheInterfacesOfTheVenue(t *testing.T) {
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)
	local := []check{{"equals": "127.0.0.1"}}
	mtuText, err := os.ReadFile("/sys/class/net/lo/mtu")
	if err != nil {
		t.Fatal(err)
	}
	mtu, err := strconv.Atoi(strings.TrimSpace(string(mtuText)))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		with check
		want string // "" passes, and any other text is what the failed check says
	}{
		{"lo", check{}, ""},
		{"lo", check{"present": false}, "lo is up with MTU"},
		{"lo", check{"mtu": check{"ge": 1500}, "address": local}, ""},
		{"lo", check{"mtu": check{"equals": mtu}}, ""}, // a number in the schema's matcher matches the kernel's decimal text
		{"lo", check{"mtu": check{"lt": 1500}}, "mtu: "},
		{"lo", check{"address": []check{{"equals": "127.0.0.1"}, {"equals": "127.0.0"}}}, `address: `},
		{"lo", check{"address": check{"not": check{"equals": "127.0.0.1"}}}, "address: "},
		{"charly-absent", check{}, "charly-absent does not exist"},
		{"charly-absent", check{"present": false}, ""},
		{"charly-absent", check{"address": local}, "does not exist"},
		{"x; echo 0x1; echo 1; exit", check{"present": false}, ""}, // a name is never a command
		{"../net/lo", check{}, "does not exist"},
		{"..", check{}, "does not exist"},
		{"--help", check{"present": false}, ""},
	} {
		input := check{"name": c.name, "present": true}
		for k, v := range c.with {
			input[k] = v
		}
		seen, failed := plugintest.Check(t.Context(), t, plugin, "interface", input, check{"run_as": "daemon"})
		if failed != "" || (seen.ExitStatus == 0) != (c.want == "") || !strings.Contains(seen.Stdout+seen.Stderr, c.want) {
			t.Errorf("%s %v: observed %+v, error %q; want %q", c.name, c.with, seen, failed, c.want)
		}
		if asked := venue.Asked(); len(asked) != 1 || asked[0].Run_as != "daemon" || asked[0].Identity != "" {
			t.Errorf("the venue was asked for %+v, want one command as daemon in the check's own venue", asked)
		}
	}
}

// A check that omits `present` expects the interface to be up: the schema's default is true. And the
// observed text names the addresses when the check asked for them.
func TestPresentAndTheAddressesInTheMessage(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	seen, failed := plugintest.Check(t.Context(), t, plugin, "interface", check{"name": "lo"}, check{"run_as": "daemon"})
	if failed != "" || seen.ExitStatus != 0 || !strings.Contains(seen.Stdout+seen.Stderr, "the interface lo is up") {
		t.Errorf("present omitted: observed %+v, error %q", seen, failed)
	}
	seen, failed = plugintest.Check(t.Context(), t, plugin, "interface", check{"name": "lo", "present": true, "address": check{"equals": "127.0.0.1"}}, check{"run_as": "daemon"})
	if failed != "" || seen.ExitStatus != 0 || !strings.Contains(seen.Stdout+seen.Stderr, "and the addresses") || !strings.Contains(seen.Stdout+seen.Stderr, "127.0.0.1") {
		t.Errorf("addresses in the message: observed %+v, error %q", seen, failed)
	}
}

func TestAnInterfaceIsUpByItsFlag(t *testing.T) {
	const wired = "2: eth0    inet 10.0.0.12/24 brd 10.0.0.255 scope global eth0\\       valid_lft forever\n" +
		"2: eth0    inet 10.0.1.1 peer 10.0.1.2/32 scope global eth0\n" +
		"2: eth0    inet6 fe80::1/64 scope link \\       valid_lft forever\n"
	for output, want := range map[string]string{
		"absent\n":                "does not exist  []",
		"0x1002\n1500\n":          "is down 1500 []",
		"0x1003\n1500\n" + wired:  "is up 1500 [10.0.0.12 10.0.1.1 fe80::1]",
		"0x9\n65536\n":            "is up 65536 []",
		"0x1003\n1500\n2: eth0\n": "is up 1500 []", // a short line is no address
		"0x1003\n":                "error",
		"1500\n":                  "error",
		"":                        "error",
	} {
		is, err := read(output)
		got := fmt.Sprintf("%s %s %v", is.state, is.mtu, is.address)
		if err != nil {
			got = "error"
		}
		if got != want {
			t.Errorf("%q: %s, %v; want %s", output, got, err, want)
		}
	}
}

func TestThePluginAnswersAnErrorWhenNothingWasSeen(t *testing.T) {
	absent := check{"name": "charly-absent", "present": false}
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve exec"))
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "interface", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("without exec: observed %+v, error %q", seen, failed)
	}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "port", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}
	for field, value := range (check{"mtu": check{"ge": 1}, "address": check{"equals": "::1"}}) {
		if seen, failed := plugintest.Check(t.Context(), t, plugin, "interface", check{"name": "lo", "present": false, field: value}, nil); !strings.HasPrefix(failed, "invalid: ") {
			t.Errorf("not up, with %s: observed %+v, error %q", field, seen, failed)
		}
	}
}

// Many images have no ip. Only a check that names an address needs it.
func TestOnlyAnAddressNeedsIP(t *testing.T) {
	bin := t.TempDir()
	for _, program := range []string{"bash", "cat"} {
		at, err := exec.LookPath(program)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(at, filepath.Join(bin, program)); err != nil {
			t.Fatal(err)
		}
	}
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	t.Setenv("PATH", bin)
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "interface", check{"name": "lo", "present": true, "mtu": check{"ge": 1500}}, nil); failed != "" || seen.ExitStatus != 0 {
		t.Errorf("without an address: observed %+v, error %q", seen, failed)
	}
	for _, address := range []check{{"equals": "127.0.0.1"}, {"not": check{"equals": "10.0.0.1"}}} {
		if seen, failed := plugintest.Check(t.Context(), t, plugin, "interface", check{"name": "lo", "present": true, "address": address}, nil); !strings.HasPrefix(failed, "unavailable: lo: ") {
			t.Errorf("the address %v without ip: observed %+v, error %q", address, seen, failed)
		}
	}
}

// An interface that exists and is down cannot be used, so it is not present.
func TestAnInterfaceThatIsDownIsNotPresent(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "cat"), []byte("#!/bin/sh\necho 0x1002\necho 1500\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	for _, present := range []bool{true, false} {
		seen, failed := plugintest.Check(t.Context(), t, plugin, "interface", check{"name": "lo", "present": present}, nil)
		if failed != "" || (seen.ExitStatus == 0) == present || !strings.Contains(seen.Stdout+seen.Stderr, "lo is down") {
			t.Errorf("present %v: observed %+v, error %q", present, seen, failed)
		}
	}
}
