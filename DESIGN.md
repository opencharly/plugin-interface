# DESIGN.md — plugin-interface: the verb `interface`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the `interface` check verb, which this repository serves. Its rules have ids of their own,
`D-INTERFACE-<n>`.

**D-INTERFACE-1 The `interface` check verb observes whether a network interface is up where the check runs,
its addresses and its MTU.** Its `name` names the interface as the system calls it. An interface is up when
it is switched on; one that is up may still have no cable or no address. `present` is `true` unless the check
writes `false`; the check passes when the interface is up and everything else it names holds, or, with
`present: false` alone, when the interface is down or does not exist.

**D-INTERFACE-2 `address` compares the interface's addresses, IPv4 and IPv6, each without its prefix length
(`127.0.0.1`, not `127.0.0.1/8`): each comparison must hold for one of them, and a `not` for all of them.**
`mtu` compares the largest packet the interface sends, in bytes.

**D-INTERFACE-3 The verb needs a shell and `cat` where the check runs, and `ip` when the check names an
address.** When it cannot look, for example because `ip` is missing, the check ends with an error and never
with a result.

## Shapes

`schema/interface.cue` holds `#InterfaceCheck`: the name, `#PresenceFields`, `address` and `mtu`.
