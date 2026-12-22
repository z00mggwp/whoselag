package main

import (
	"encoding/binary"
	"errors"
	"net"
	"os"
	"syscall"
	"unsafe"
)

var (
	iphlpapi      = syscall.NewLazyDLL("iphlpapi.dll")
	kernel32      = syscall.NewLazyDLL("kernel32.dll")
	icmpCreate    = iphlpapi.NewProc("IcmpCreateFile")
	icmpClose     = iphlpapi.NewProc("IcmpCloseHandle")
	icmpSend      = iphlpapi.NewProc("IcmpSendEcho")
	setConsole    = kernel32.NewProc("SetConsoleMode")
	setOutputPage = kernel32.NewProc("SetConsoleOutputCP")
	uiLanguage    = kernel32.NewProc("GetUserDefaultUILanguage")
)

// IP_OPTION_INFORMATION
type ipOptions struct {
	ttl, tos, flags, size uint8
	data                  uintptr
}

// ICMP_ECHO_REPLY
type echoReply struct {
	address, status, time uint32
	size, reserved        uint16
	data                  uintptr
	options               ipOptions
}

// ping needs no administrator: Windows sends the packet itself.
// It answers with the address that replied, which is a station on the way if ttl is small.
func ping(to net.IP, ttl int, timeout int) (from net.IP, reached bool, ms float64) {
	ip := to.To4()
	if ip == nil {
		return nil, false, lost
	}
	handle, _, _ := icmpCreate.Call()
	if handle == 0 || handle == ^uintptr(0) {
		return nil, false, lost
	}
	defer icmpClose.Call(handle)
	data := make([]byte, 32)
	reply := make([]byte, 512)
	options := ipOptions{ttl: uint8(ttl)}
	start := now()
	n, _, _ := icmpSend.Call(handle, uintptr(binary.LittleEndian.Uint32(ip)), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)),
		uintptr(unsafe.Pointer(&options)), uintptr(unsafe.Pointer(&reply[0])), uintptr(len(reply)), uintptr(timeout))
	took := now() - start
	if n == 0 {
		return nil, false, lost
	}
	r := (*echoReply)(unsafe.Pointer(&reply[0]))
	from = make(net.IP, 4)
	binary.LittleEndian.PutUint32(from, r.address)
	switch r.status {
	case 0:
		return from, true, took
	case 11013: // the packet ran out of stations
		return from, false, took
	}
	return nil, false, lost
}

func gateway(local net.IP) (net.IP, string, error) {
	size := uint32(16 << 10)
	for {
		buffer := make([]byte, size)
		first := (*syscall.IpAdapterInfo)(unsafe.Pointer(&buffer[0]))
		err := syscall.GetAdaptersInfo(first, &size)
		if err == syscall.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		for a := first; a != nil; a = a.Next {
			for ip := &a.IpAddressList; ip != nil; ip = ip.Next {
				if !local.Equal(net.ParseIP(text(ip.IpAddress.String[:]))) {
					continue
				}
				link := map[uint32]string{6: "cable", 71: "wifi"}[a.Type]
				for g := &a.GatewayList; g != nil; g = g.Next {
					if found := net.ParseIP(text(g.IpAddress.String[:])).To4(); found != nil && !found.IsUnspecified() {
						return found, link, nil
					}
				}
				return nil, link, nil
			}
		}
		return nil, "", errors.New("no adapter found")
	}
}

func text(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func systemLanguage() string {
	if id, _, _ := uiLanguage.Call(); id&0x3ff == 0x1f {
		return "tr"
	}
	return "en"
}

// prepare says whether the screen can be drawn again and again.
func prepare() bool {
	setOutputPage.Call(65001)
	handle := syscall.Handle(os.Stdout.Fd())
	var mode uint32
	if syscall.GetConsoleMode(handle, &mode) != nil {
		return false
	}
	ok, _, _ := setConsole.Call(uintptr(handle), uintptr(mode|4))
	return ok != 0
}
