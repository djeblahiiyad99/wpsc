package scanner

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func ParsePorts(spec string) ([]int, error) {
	seen := make(map[int]struct{})

	for _, rawToken := range strings.Split(spec, ",") {
		token := strings.TrimSpace(rawToken)
		if token == "" {
			continue
		}

		if strings.Contains(token, "-") {
			bounds := strings.SplitN(token, "-", 2)
			start, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err1 != nil || err2 != nil || start < 1 || end > 65535 || start > end {
				return nil, fmt.Errorf("invalid port range '%s'", token)
			}
			for p := start; p <= end; p++ {
				seen[p] = struct{}{}
			}
		} else {
			port, err := strconv.Atoi(token)
			if err != nil || port < 1 || port > 65535 {
				return nil, fmt.Errorf("invalid port '%s'", token)
			}
			seen[port] = struct{}{}
		}
	}

	if len(seen) == 0 {
		return nil, fmt.Errorf("no valid ports provided")
	}

	ports := make([]int, 0, len(seen))
	for p := range seen {
		ports = append(ports, p)
	}
	sort.Ints(ports)
	return ports, nil
}