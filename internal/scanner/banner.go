package scanner

import (
	"fmt"
	"net"
	"strings"
	"time"
)

func GrabBanner(ip net.IP, port int, timeoutMS int) string {
	d := time.Duration(timeoutMS) * time.Millisecond
	if d < 150*time.Millisecond {
		d = 150 * time.Millisecond
	}

	address := net.JoinHostPort(ip.String(), fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("tcp", address, d)
	if err != nil {
		return ""
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(d))

	if port == 80 || port == 8080 || port == 8000 {
		_, _ = conn.Write([]byte("HEAD / HTTP/1.0\r\nHost: localhost\r\n\r\n"))
	}

	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil || n == 0 {
		return ""
	}

	raw := string(buf[:n])
	firstLine := strings.SplitN(raw, "\n", 2)[0]
	firstLine = strings.TrimSpace(firstLine)

	var b strings.Builder
	for _, r := range firstLine {
		if r >= 32 && r != 127 {
			b.WriteRune(r)
			if b.Len() >= 120 {
				break
			}
		}
	}
	return b.String()
}