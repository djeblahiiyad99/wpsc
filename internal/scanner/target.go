package scanner

import (
	"fmt"
	"net"
	"time"
)

func ResolveTarget(target string, timeoutMS int) (net.IP, error) {
	if ip := net.ParseIP(target); ip != nil {
		return ip, nil
	}

	d := time.Duration(timeoutMS) * time.Millisecond
	if d < 500*time.Millisecond {
		d = 2 * time.Second
	}

	resolver := &net.Resolver{}
	ips, err := resolver.LookupIP(nilContextWithTimeout(d), "ip", target)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve target '%s': %w", target, err)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no IP addresses found for '%s'", target)
	}

	for _, ip := range ips {
		if v4 := ip.To4(); v4 != nil {
			return v4, nil
		}
	}
	return ips[0], nil
}