#!/bin/sh
# Builds a small internet out of four network namespaces and breaks one link after the other:
#   home computer --- router --- provider --- server
# Usage: sudo test/network.sh ./whoselag 'loss 20%'
set -e
program=$(realpath "$1")
all="wl-home wl-router wl-provider wl-server"
clean() { for n in $all; do ip netns del "$n" 2>/dev/null || true; done; }
trap clean EXIT
clean
for n in $all; do
    ip netns add "$n"
    ip -n "$n" link set lo up
    ip netns exec "$n" sysctl -qw net.ipv4.ip_forward=1 net.ipv4.icmp_ratelimit=0
done
link() { # left right net
    ip link add name "$3a" netns "$1" type veth peer name "$3b" netns "$2"
    ip -n "$1" addr add "$4.1/24" dev "$3a"; ip -n "$2" addr add "$4.2/24" dev "$3b"
    ip -n "$1" link set "$3a" up; ip -n "$2" link set "$3b" up
}
link wl-home wl-router one 192.168.50
link wl-router wl-provider two 10.60.0
link wl-provider wl-server three 10.70.0
ip -n wl-home route add default via 192.168.50.2
ip -n wl-router route add default via 10.60.0.2
ip -n wl-provider route add 192.168.50.0/24 via 10.60.0.1
ip -n wl-provider route add default via 10.70.0.2
ip -n wl-server route add default via 10.70.0.1

check() { # wanted
    ip netns exec wl-home "$program" --target 10.70.0.2 --seconds 20 --json > result.json
    got=$(sed -n 's/.*"verdict": "\(.*\)".*/\1/p' result.json)
    echo "wanted $1, got $got"
    [ "$got" = "$1" ] || { cat result.json; exit 1; }
}
# shellcheck disable=SC2086 # the trouble is several words
break_link() { ip netns exec "$1" tc qdisc add dev "$2" root netem $3; }
mend() { ip netns exec "$1" tc qdisc del dev "$2" root; }

check fine
trouble=$2
break_link wl-home onea "$trouble"; check home; mend wl-home onea
break_link wl-router twoa "$trouble"; check line; mend wl-router twoa
break_link wl-provider threea "$trouble"; check beyond; mend wl-provider threea
# the example of the README
break_link wl-home onea "delay 4ms 3ms loss 15%"
break_link wl-router twoa "delay 9ms 2ms"
break_link wl-provider threea "delay 12ms 3ms"
ip netns exec wl-home "$program" --target 10.70.0.2 --seconds 20 --lang en
