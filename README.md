# plugin-interface

The `interface` check verb: whether a network interface is up where the check runs, its addresses and its MTU.

## What it provides

- `verb:interface` — takes the `name` of an interface, and `present`, which is `true` unless the check writes
  `false`. The check passes when the interface is up and everything else it names holds, or, with
  `present: false` alone, when the interface is down or does not exist.
- `address` compares the interface's addresses, IPv4 and IPv6, each without its prefix length: `127.0.0.1`, not
  `127.0.0.1/8`. Each comparison must hold for one of them, and a `not` for all of them.
- `mtu` compares the largest packet the interface sends, in bytes.

An interface is up when it is switched on. One that is up may still have no cable or no address.

The verb needs a shell and `cat` where the check runs, and `ip` when the check names an address. When it cannot
look, for example because `ip` is missing, the check ends with an error and never with a result.

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the interface:

```yaml
- check: the loopback interface has both of its addresses
  interface: {name: lo, address: [{equals: 127.0.0.1}, {equals: "::1"}]}

- check: the storage network takes large packets
  interface: {name: eth1, mtu: {ge: 9000}}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-interface/plugin-interface/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
