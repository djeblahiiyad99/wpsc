package scanner

import (
	"fmt"
	"strconv"
	"strings"
)

type ScanConfig struct {
	Concurrency int
	TimeoutMS   int
	RateMS      int
}

func BuildConfig(fastCode string, concurrencyOverride, timeoutOverride, rateOverride int) (ScanConfig, error) {
	cfg := ScanConfig{
		Concurrency: 2048,
		TimeoutMS:   250,
		RateMS:      0,
	}

	if strings.TrimSpace(fastCode) != "" {
		parts := strings.Split(strings.TrimSpace(fastCode), ".")
		if len(parts) == 3 {
			p1, err := strconv.Atoi(strings.TrimSpace(parts[0]))
			if err != nil {
				return cfg, fmt.Errorf("invalid first segment in -f code: %s", parts[0])
			}
			p2, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err != nil {
				return cfg, fmt.Errorf("invalid second segment in -f code: %s", parts[1])
			}
			p3, err := strconv.Atoi(strings.TrimSpace(parts[2]))
			if err != nil {
				return cfg, fmt.Errorf("invalid third segment in -f code: %s", parts[2])
			}

			if p1 < 1 {
				p1 = 1
			}
			if p2 < 1 {
				p2 = 1
			}

			c := p1 * 32
			if c < 64 {
				c = 64
			}
			if c > 16384 {
				c = 16384
			}

			t := p2 * 50
			if t < 50 {
				t = 50
			}
			if t > 5000 {
				t = 5000
			}

			r := p3 - 13
			if r < 0 {
				r = 0
			}

			cfg.Concurrency = c
			cfg.TimeoutMS = t
			cfg.RateMS = r
		} else {
			switch strings.ToLower(strings.TrimSpace(fastCode)) {
			case "insane":
				cfg.Concurrency = 8192
				cfg.TimeoutMS = 120
				cfg.RateMS = 0
			case "fast":
				cfg.Concurrency = 4096
				cfg.TimeoutMS = 200
				cfg.RateMS = 0
			case "stealth":
				cfg.Concurrency = 256
				cfg.TimeoutMS = 600
				cfg.RateMS = 5
			default:
				return cfg, fmt.Errorf("unsupported -f value '%s': use 124.03.13 or insane/fast/stealth", fastCode)
			}
		}
	}

	if concurrencyOverride > 0 {
		cfg.Concurrency = concurrencyOverride
	}
	if timeoutOverride > 0 {
		cfg.TimeoutMS = timeoutOverride
	}
	if rateOverride >= 0 && rateOverride > 0 {
		cfg.RateMS = rateOverride
	}

	return cfg, nil
}