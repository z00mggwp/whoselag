//go:build !windows

package main

import (
	"context"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ping asks the ping program of the system, which has the right to send such packets.
func ping(to net.IP, ttl int, timeout int) (from net.IP, reached bool, ms float64) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout+1500)*time.Millisecond)
	defer cancel()
	seconds := strconv.Itoa((timeout + 999) / 1000)
	args := []string{"-n", "-c", "1", "-W", seconds, "-t", strconv.Itoa(ttl), to.String()}
	if runtime.GOOS == "darwin" {
		args = []string{"-n", "-c", "1", "-W", strconv.Itoa(timeout), "-m", strconv.Itoa(ttl), to.String()}
	}
	cmd := exec.CommandContext(ctx, "ping", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	// Ctrl+C in the terminal must reach only this program
	cmd.SysProcAttr = ownGroup()
	start := now()
	out, _ := cmd.CombinedOutput()
	return parsePing(string(out), now()-start)
}

var (
	answered = regexp.MustCompile(`(?m)from ([0-9.]+).*time[=<]([0-9.]+) ?ms`)
	expired  = regexp.MustCompile(`(?mi)from ([0-9.]+).*(time to live|ttl) exceeded`)
)

func parsePing(out string, took float64) (net.IP, bool, float64) {
	if m := answered.FindStringSubmatch(out); m != nil {
		if ms, err := strconv.ParseFloat(m[2], 64); err == nil {
			return net.ParseIP(m[1]).To4(), true, ms
		}
	}
	if m := expired.FindStringSubmatch(out); m != nil {
		return net.ParseIP(m[1]).To4(), false, took
	}
	return nil, false, lost
}

func gateway(net.IP) (net.IP, string, error) {
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("route", "-n", "get", "default").Output()
		if err != nil {
			return nil, "", err
		}
		m := regexp.MustCompile(`gateway: ([0-9.]+)`).FindStringSubmatch(string(out))
		if m == nil {
			return nil, "", nil
		}
		return net.ParseIP(m[1]).To4(), "", nil
	}
	table, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return nil, "", err
	}
	ip, name, err := parseRoute(string(table))
	link := "cable"
	if _, err := os.Stat("/sys/class/net/" + name + "/wireless"); err == nil {
		link = "wifi"
	}
	return ip, link, err
}

// parseRoute finds the default route with the smallest metric. A VPN has no gateway.
func parseRoute(table string) (net.IP, string, error) {
	var best net.IP
	name, lowest := "", 1<<31-1
	for _, line := range strings.Split(table, "\n") {
		f := strings.Fields(line)
		if len(f) < 8 || f[1] != "00000000" || f[7] != "00000000" {
			continue
		}
		metric, err := strconv.Atoi(f[6])
		raw, err2 := hex.DecodeString(f[2])
		if err != nil || err2 != nil || len(raw) != 4 || metric >= lowest {
			continue
		}
		lowest, name = metric, f[0]
		best = net.IPv4(raw[3], raw[2], raw[1], raw[0]).To4()
	}
	if name == "" {
		return nil, "", errors.New("no default route")
	}
	if best.IsUnspecified() {
		return nil, name, nil
	}
	return best, name, nil
}

func systemLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			if strings.HasPrefix(v, "tr") {
				return "tr"
			}
			return "en"
		}
	}
	return "en"
}

func prepare() bool {
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}
