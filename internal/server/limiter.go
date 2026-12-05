package server

import (
	"net"
	"sync"
)

// ConnectionLimiter bounds simultaneous connections globally and per remote IP.
type ConnectionLimiter struct {
	mu       sync.Mutex
	maxTotal int
	maxPerIP int
	active   int
	byIP     map[string]int
}

func NewConnectionLimiter(maxTotal, maxPerIP int) *ConnectionLimiter {
	if maxTotal < 1 {
		maxTotal = 256
	}
	if maxPerIP < 1 {
		maxPerIP = 8
	}
	return &ConnectionLimiter{
		maxTotal: maxTotal,
		maxPerIP: maxPerIP,
		byIP:     make(map[string]int),
	}
}

func remoteIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return host
}

func (l *ConnectionLimiter) Acquire(remoteAddr string) bool {
	ip := remoteIP(remoteAddr)
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.active >= l.maxTotal || l.byIP[ip] >= l.maxPerIP {
		return false
	}
	l.active++
	l.byIP[ip]++
	return true
}

func (l *ConnectionLimiter) Release(remoteAddr string) {
	ip := remoteIP(remoteAddr)
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.byIP[ip] == 0 {
		return
	}
	l.active--
	l.byIP[ip]--
	if l.byIP[ip] == 0 {
		delete(l.byIP, ip)
	}
}

func (l *ConnectionLimiter) Active() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.active
}
