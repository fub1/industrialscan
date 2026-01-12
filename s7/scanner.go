package s7

import (
	"net"
	"strings"
	"sync"
)

type ScanTarget struct {
	MAC string
	IP  net.IP
}

// ResultCallback is a function to update the host info
type ResultCallback func(mac string, orderCode string, isLegacy bool, isLocked bool)

func Scan(targets []ScanTarget, workers int, callback ResultCallback) {
	if workers > 5 {
		workers = 5 // Enforce safety limit
	}
	
	jobs := make(chan ScanTarget, len(targets))
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for target := range jobs {
				scanOne(target, callback)
			}
		}()
	}

	for _, t := range targets {
		jobs <- t
	}
	close(jobs)
	wg.Wait()
}

func scanOne(target ScanTarget, cb ResultCallback) {
	client := NewSafeS7Client(target.IP.String())
	defer client.Close()

	if err := client.Connect(); err != nil {
		// Connection failed - just return, offline or not S7
		return
	}

	code, err := client.GetOrderCode()
	if err == nil && code != "" {
		cb(target.MAC, code, false, false)
		return
	}

	if IsLockedError(err) {
		cb(target.MAC, "", false, true)
		return
	}

	// Try Legacy if generic error or empty code
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	
	if strings.Contains(errMsg, "Function not implemented") || strings.Contains(errMsg, "not supported") || code == "" {
		if client.CheckLegacy200Smart() {
			cb(target.MAC, "", true, false)
		}
	}
}
