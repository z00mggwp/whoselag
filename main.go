// whoselag tells whether lag comes from your Wi-Fi, your line or further away.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"
)

const version = "0.1.0"

const (
	pace    = 500 * time.Millisecond
	timeout = 1000 // ms
)

var began = time.Now()

func now() float64 { return float64(time.Since(began)) / float64(time.Millisecond) }

// place is one of the three points that are measured all the time.
type place struct {
	name  string
	ips   []net.IP
	mu    sync.Mutex
	times []float64
}

// ask pings all addresses of the place and keeps the best answer in slot i.
// One server that has a bad moment is not the internet.
func (p *place) ask(i int) {
	best := float64(lost)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, ip := range p.ips {
		wg.Add(1)
		go func(ip net.IP) {
			defer wg.Done()
			_, reached, ms := ping(ip, 128, timeout)
			mu.Lock()
			if reached && (best == lost || ms < best) {
				best = ms
			}
			mu.Unlock()
		}(ip)
	}
	wg.Wait()
	p.mu.Lock()
	p.times[i] = best
	p.mu.Unlock()
}

func (p *place) copy(n int) []float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if n > len(p.times) {
		n = len(p.times)
	}
	return append([]float64(nil), p.times[:n]...)
}

const levels = "▁▂▃▄▅▆▇█"

// strip draws the last width pings, the higher the slower.
func strip(times []float64, width int) string {
	if len(times) > width {
		times = times[len(times)-width:]
	}
	var out strings.Builder
	for _, ms := range times {
		if ms == lost {
			out.WriteByte('x')
			continue
		}
		level := 0
		for _, limit := range []float64{15, 30, 50, 80, 120, 180, 260} {
			if ms >= limit {
				level++
			}
		}
		out.WriteRune([]rune(levels)[level])
	}
	return out.String() + strings.Repeat(" ", width-len(times))
}

func (l language) row(name string, answersAtAll bool, times []float64) string {
	if !answersAtAll {
		return fmt.Sprintf("  %-14s %s", name, l.noReply)
	}
	s := measure(times)
	loss := 0.0
	if s.Count > 0 {
		loss = 100 * float64(s.Lost) / float64(s.Count)
	}
	usual, worst := "   -", "   -"
	if s.answers() {
		usual, worst = fmt.Sprintf("%4.0f", s.Median), fmt.Sprintf("%4.0f", s.Worst)
	}
	return fmt.Sprintf("  %-14s %s  %s %s ms  %s %s ms  %s %3.0f%%  %s %d", name, strip(times, 40), l.usual, usual, l.worst, worst, l.lost, loss, l.spikes, s.Spikes)
}

// provider looks for the first station behind the router that answers pings itself.
func provider(router net.IP, target net.IP) net.IP {
	type station struct {
		from    net.IP
		reached bool
	}
	found := make([]station, 6)
	var wg sync.WaitGroup
	for i := range found {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for try := 0; try < 3 && found[i].from == nil; try++ {
				found[i].from, found[i].reached, _ = ping(target, i+2, timeout)
			}
		}(i)
	}
	wg.Wait()
	for _, s := range found {
		if s.reached {
			return nil
		}
		// 192.168 is still at home, for example a modem in front of the router
		if s.from == nil || s.from.Equal(router) || s.from[0] == 192 && s.from[1] == 168 {
			continue
		}
		for try := 0; try < 3; try++ {
			if _, ok, _ := ping(s.from, 128, timeout); ok {
				return s.from
			}
		}
	}
	return nil
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "whoselag: "+format+"\n", args...)
	os.Exit(2)
}

func main() {
	seconds := flag.Int("seconds", 60, "how long to measure")
	target := flag.String("target", "", "a server to measure instead of 1.1.1.1 and 8.8.8.8, for example of your game")
	lang := flag.String("lang", systemLanguage(), "en or tr")
	asJSON := flag.Bool("json", false, "print the result as JSON")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "whoselag tells whether lag comes from your Wi-Fi, your line or further away.\n\n  whoselag [options]")
		fmt.Fprintln(os.Stderr)
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("whoselag", version)
		return
	}
	l, ok := words[*lang]
	if !ok {
		fail("--lang: %s is not en or tr", *lang)
	}
	if flag.NArg() > 0 {
		fail("unexpected %q, see --help", flag.Arg(0))
	}
	if *seconds < 10 || *seconds > 86400 {
		fail("--seconds must be from 10 to 86400")
	}
	live := prepare() && !*asJSON

	inet := &place{name: l.internet, ips: []net.IP{net.IPv4(1, 1, 1, 1).To4(), net.IPv4(8, 8, 8, 8).To4()}}
	if *target != "" {
		address, err := net.ResolveIPAddr("ip4", *target)
		if err != nil {
			fail("cannot find %s: %v", *target, err)
		}
		inet.ips, inet.name = []net.IP{address.IP.To4()}, *target
		if len(inet.name) > 14 {
			inet.name = inet.name[:13] + "…"
		}
	}

	// connecting with UDP sends nothing, but tells which adapter would be used
	conn, err := net.Dial("udp4", net.JoinHostPort(inet.ips[0].String(), "53"))
	if err != nil {
		fail("this computer has no connection: %v", err)
	}
	local := conn.LocalAddr().(*net.UDPAddr).IP
	conn.Close()
	routerIP, link, err := gateway(local)
	if err != nil {
		fail("cannot find the router: %v", err)
	}
	vpn := routerIP == nil
	router, line := &place{name: l.router}, &place{name: l.provider}
	if routerIP != nil {
		router.ips = []net.IP{routerIP}
		if ip := provider(routerIP, inet.ips[0]); ip != nil {
			line.ips = []net.IP{ip}
		}
	}
	places := []*place{router, line, inet}

	if !*asJSON {
		if name := map[string]string{"wifi": l.wifi, "cable": l.cable}[link]; name != "" {
			fmt.Println(name)
		}
		if vpn {
			fmt.Println(l.vpn)
		}
		fmt.Println(l.measuring)
		fmt.Println()
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	total := *seconds * int(time.Second/pace)
	var wg sync.WaitGroup
	draw := func(n int, again bool) {
		if again {
			fmt.Printf("\x1b[%dA", len(places))
		}
		for _, p := range places {
			row := l.row(p.name, len(p.ips) > 0, p.copy(n))
			if again {
				row += "\x1b[K"
			}
			fmt.Println(row)
		}
	}
	ticker := time.NewTicker(pace)
	defer ticker.Stop()
	sent := 0
measuring:
	for ; sent < total; sent++ {
		for _, p := range places {
			p.mu.Lock()
			p.times = append(p.times, lost)
			p.mu.Unlock()
			wg.Add(1)
			go func(p *place, i int) {
				defer wg.Done()
				p.ask(i)
			}(p, sent)
		}
		// the newest pings are still under way
		if done := sent - timeout/int(pace/time.Millisecond); live && done >= 0 {
			draw(done, done > 0)
		}
		select {
		case <-ticker.C:
		case <-stop:
			sent++
			break measuring
		}
	}
	wg.Wait()

	stats := make([]Stats, len(places))
	for i, p := range places {
		if len(p.ips) > 0 {
			stats[i] = measure(p.copy(sent))
		}
	}
	blame := judge(stats[0], stats[1], stats[2])
	if *asJSON {
		out, _ := json.MarshalIndent(map[string]any{
			"verdict": blame, "link": link, "vpn": vpn, "router": stats[0], "provider": stats[1], "internet": stats[2],
		}, "", "  ")
		fmt.Println(string(out))
		return
	}
	draw(sent, live && sent > timeout/int(pace/time.Millisecond))
	fmt.Println()
	for i, text := range l.verdict(blame, link) {
		if i == 0 {
			fmt.Println(">", text)
		} else {
			fmt.Println(" ", text)
		}
	}
}
