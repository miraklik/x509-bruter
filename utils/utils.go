package utils

import (
	"bufio"
	"math/rand"
	"net"
	"os"
	"sync"
	"time"
	"x25d/flags"
)

const (
	PLUS     = "[+]"
	MINUS    = "[-]"
	ASTERIKS = "[*]"

	TC_RDP = 0
)

var (
	mu        *sync.RWMutex
	userAgent []string
)

func ReadLines(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func RandInt(max int) int {
	return rand.Intn(max)
}

func GetRandomUserAgent(file string) string {
	text := ReadLines(file)
	mu.RLock()
	defer mu.RUnlock()
	return userAgent[rand.Intn(len(text))]
}

func PortIsLive(host string) bool {
	conn, err := net.DialTimeout("tcp", host, time.Duration(*flags.Timeout)*time.Second)
	if err != nil {
		return false
	}
	conn.Close()

	return true
}
