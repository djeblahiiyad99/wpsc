package scanner

import (
	"context"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

type PortResult struct {
	Port      int    `json:"port"`
	State     string `json:"state"`
	LatencyMS int64  `json:"latency_ms"`
	Banner    string `json:"banner,omitempty"`
}

type ScanSummary struct {
	Target     string       `json:"target"`
	IP         string       `json:"ip"`
	TotalPorts int          `json:"total_ports"`
	OpenPorts  []PortResult `json:"open_ports"`
	ElapsedMS  int64        `json:"elapsed_ms"`
}

func nilContextWithTimeout(d time.Duration) context.Context {
	ctx, _ := context.WithTimeout(context.Background(), d)
	return ctx
}

func RunScan(targetLabel string, ip net.IP, ports []int, cfg ScanConfig, enableBanner bool) ScanSummary {
	start := time.Now()
	jobs := make(chan int, cfg.Concurrency)
	resultsCh := make(chan PortResult, 256)

	var wg sync.WaitGroup
	for i := 0; i < cfg.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			timeoutDur := time.Duration(cfg.TimeoutMS) * time.Millisecond
			for port := range jobs {
				if cfg.RateMS > 0 {
					time.Sleep(time.Duration(cfg.RateMS) * time.Millisecond)
				}

				addr := net.JoinHostPort(ip.String(), fmt.Sprintf("%d", port))
				t0 := time.Now()
				conn, err := net.DialTimeout("tcp", addr, timeoutDur)
				if err == nil {
					latency := time.Since(t0).Milliseconds()
					_ = conn.Close()

					banner := ""
					if enableBanner {
						banner = GrabBanner(ip, port, cfg.TimeoutMS)
					}

					resultsCh <- PortResult{
						Port:      port,
						State:     "open",
						LatencyMS: latency,
						Banner:    banner,
					}
				}
			}
		}()
	}

	go func() {
		for _, p := range ports {
			jobs <- p
		}
		close(jobs)
		wg.Wait()
		close(resultsCh)
	}()

	openPorts := make([]PortResult, 0)
	for res := range resultsCh {
		if res.Banner != "" {
			fmt.Printf("[OPEN] %-5d | %d ms | %s\n", res.Port, res.LatencyMS, res.Banner)
		} else {
			fmt.Printf("[OPEN] %-5d | %d ms\n", res.Port, res.LatencyMS)
		}
		openPorts = append(openPorts, res)
	}

	sort.Slice(openPorts, func(i, j int) bool {
		return openPorts[i].Port < openPorts[j].Port
	})

	return ScanSummary{
		Target:     targetLabel,
		IP:         ip.String(),
		TotalPorts: len(ports),
		OpenPorts:  openPorts,
		ElapsedMS:  time.Since(start).Milliseconds(),
	}
}