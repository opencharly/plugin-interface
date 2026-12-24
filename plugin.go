// Package netinterface is the `interface` check verb: it observes whether a network interface of the place the
// check runs in is up, its addresses and its MTU (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package netinterface

import (
	"context"
	"embed"
	"fmt"
	"strings"

	"github.com/opencharly/plugin-interface/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	"github.com/opencharly/spec/matchers"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/shellquote"
	"github.com/opencharly/spec/spec"
)

//go:embed cue.mod schema
var module embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewVerbServer("github.com/opencharly/plugin-interface", module, "schema", "interface", observe)
}

func observe(ctx context.Context, check *sdk.VerbCheck, in params.InterfaceCheck) (spec.CheckOutput, error) {
	if !in.Present && (in.Mtu.Op != "" || len(in.Address) > 0) {
		return spec.CheckOutput{}, callerror.Errorf("invalid", "an interface that must not be up has nothing to compare: write present: false alone")
	}
	// Each interface is a directory with an ifindex, and none has a slash in its name.
	script := "name=" + shellquote.ShellQuote(string(in.Name)) + `; case "$name" in */*) echo absent; exit;; esac
cd /sys/class/net && if [ -e "$name/ifindex" ]; then cat "./$name/flags" "./$name/mtu"`
	if len(in.Address) > 0 {
		script += ` && ip -o addr show dev "$name"`
	}
	stdout, stderr, exit, err := check.Run(ctx, script+"; else echo absent; fi")
	if err != nil {
		return spec.CheckOutput{}, err
	}
	if exit != 0 {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: %s", in.Name, strings.TrimSpace(stderr))
	}
	is, err := read(stdout)
	if err != nil {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: %s", in.Name, err)
	}
	seen := fmt.Sprintf("the interface %s %s", in.Name, is.state)
	if is.state == up {
		seen += " with MTU " + is.mtu
	}
	if len(in.Address) > 0 && is.state == up {
		seen += fmt.Sprintf(" and the addresses %q", is.address)
	}
	if (is.state == up) != in.Present {
		return kit.Failf("%s", seen), nil
	}
	if err := matchers.Match(is.mtu, in.Mtu); err != nil {
		return kit.Failf("%s: mtu: %s", seen, err), nil
	}
	if err := matchers.MatchEach(is.address, in.Address); err != nil {
		return kit.Failf("%s: address: %s", seen, err), nil
	}
	return kit.Observe(seen), nil
}

// The states of an interface. One that is down cannot be used, so a check counts it as not present.
const (
	absent = "does not exist"
	down   = "is down"
	up     = "is up"
)

type seen struct {
	state, mtu string
	address    []string
}

// iffUp is IFF_UP, the flag of an interface that is up, netdevice(7).
const iffUp = 0x1

// read reads `absent`, or the flags, the MTU and the lines of `ip -o addr show`. Such a line is
// `<index>: <name> <family> <address>/<prefix length> …`, and without the length when the address has a peer.
func read(output string) (is seen, err error) {
	if output == "absent\n" {
		return seen{state: absent}, nil
	}
	flags, rest, _ := strings.Cut(output, "\n")
	mtu, addresses, _ := strings.Cut(rest, "\n")
	var set uint32
	if _, err := fmt.Sscanf(flags+" "+mtu, "0x%x %s", &set, &is.mtu); err != nil {
		return is, fmt.Errorf("the kernel says %q: %w", output, err)
	}
	is.state = down
	if set&iffUp != 0 {
		is.state = up
	}
	for line := range strings.Lines(addresses) {
		if f := strings.Fields(line); len(f) > 3 {
			address, _, _ := strings.Cut(f[3], "/")
			is.address = append(is.address, address)
		}
	}
	return is, nil
}
