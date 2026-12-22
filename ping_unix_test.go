//go:build !windows

package main

import "testing"

func TestParsePing(t *testing.T) {
	cases := []struct {
		out     string
		from    string
		reached bool
		ms      float64
	}{
		{"64 bytes from 192.0.2.1: icmp_seq=1 ttl=57 time=12.4 ms\n", "192.0.2.1", true, 12.4},
		{"64 bytes from 192.0.2.1: icmp_seq=0 ttl=57 time=12 ms\n", "192.0.2.1", true, 12},
		{"From 198.51.100.7 icmp_seq=1 Time to live exceeded\n", "198.51.100.7", false, 5},
		{"92 bytes from 198.51.100.7: Time to live exceeded\n", "198.51.100.7", false, 5},
		{"1 packets transmitted, 0 received, 100% packet loss\n", "<nil>", false, lost},
		{"From 192.0.2.9 icmp_seq=1 Destination Host Unreachable\n", "<nil>", false, lost},
	}
	for _, c := range cases {
		from, reached, ms := parsePing(c.out, 5)
		if from.String() != c.from || reached != c.reached || ms != c.ms {
			t.Errorf("%q: %v %v %v", c.out, from, reached, ms)
		}
	}
}

func TestParseRoute(t *testing.T) {
	head := "Iface\tDestination\tGateway\tFlags\tRefCnt\tUse\tMetric\tMask\tMTU\tWindow\tIRTT\n"
	ip, name, err := parseRoute(head + "eth0\t00000000\t0101A8C0\t0003\t0\t0\t600\t00000000\t0\t0\t0\nwlan0\t00000000\tFE01A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\neth0\t0001A8C0\t00000000\t0001\t0\t0\t0\t00FFFFFF\t0\t0\t0\n")
	if ip.String() != "192.168.1.254" || name != "wlan0" || err != nil {
		t.Error(ip, name, err)
	}
	if ip, name, _ = parseRoute(head + "tun0\t00000000\t00000000\t0001\t0\t0\t50\t00000000\t0\t0\t0\n"); ip != nil || name != "tun0" {
		t.Error(ip, name)
	}
	if _, _, err = parseRoute(head); err == nil {
		t.Error("no route, no error")
	}
}
