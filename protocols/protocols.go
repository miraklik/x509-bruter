package protocols

import (
	"crypto/tls"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
	"x25d/flags"
	"x25d/utils"

	"golang.org/x/crypto/ssh"
	"golang.org/x/net/proxy"
)

func DialWithProxy(addr string, proxies []string) (net.Conn, error) {
	if len(proxies) == 0 {
		dialer := &net.Dialer{Timeout: time.Duration(*flags.Timeout) * time.Second}
		conn, err := dialer.Dial("tcp", addr)
		if err != nil {
			return nil, fmt.Errorf("direct dial failed: %w", err)
		}
		return conn, nil
	}

	proxyAddr := proxies[rand.Intn(len(proxies))]
	baseDialer := &net.Dialer{Timeout: time.Duration(*flags.Timeout) * time.Second}
	dialer, err := proxy.SOCKS5("tcp", proxyAddr, nil, baseDialer)
	if err != nil {
		return nil, fmt.Errorf("proxy init failed (%s): %w", proxyAddr, err)
	}
	conn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("proxy dial failed (%s): %w", proxyAddr, err)
	}
	return conn, nil
}

func TryTelnet(user, pass, host string, proxies []string) bool {
	conn, err := DialWithProxy(host, proxies)
	if err != nil {
		return false
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(time.Duration(*flags.Timeout) * time.Second))

	buf := make([]byte, 256)
	_, _ = conn.Read(buf)

	time.Sleep(time.Duration(300+utils.RandInt(700)) * time.Millisecond)
	_, _ = conn.Write([]byte(user + "\r\n"))
	time.Sleep(time.Duration(400+utils.RandInt(600)) * time.Millisecond)
	_, _ = conn.Write([]byte(pass + "\r\n"))

	respBuf := make([]byte, 512)
	n, err := conn.Read(respBuf)
	if err != nil {
		return false
	}
	response := strings.ToLower(string(respBuf[:n]))

	if strings.Contains(response, "#") || strings.Contains(response, "$") ||
		strings.Contains(response, ">") || strings.Contains(response, "login successful") {
		fmt.Printf("%s Telnet login successful: %s:%s\n", utils.PLUS, user, pass)
		return true
	}

	return false
}

func TrySSH(user, pass, host string, proxies []string) bool {
	config := &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{ssh.Password(pass)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         time.Duration(*flags.Timeout) * time.Second,
	}

	if len(proxies) > 0 {
		conn, err := DialWithProxy(host, proxies)
		if err != nil {
			return false
		}
		defer conn.Close()

		clientConn, chans, reqs, err := ssh.NewClientConn(conn, host, config)
		if err != nil {
			return false
		}
		client := ssh.NewClient(clientConn, chans, reqs)
		client.Close()
	} else {
		client, err := ssh.Dial("tcp", host, config)
		if err != nil {
			return false
		}
		client.Close()
	}
	fmt.Printf("%s SSH login successful: %s:%s\n", utils.PLUS, user, pass)
	return true
}

func TryFTP(user, pass, host string, proxies []string) bool {
	conn, err := DialWithProxy(host, proxies)
	if err != nil {
		return false
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(time.Duration(*flags.Timeout) * time.Second))
	text := textproto.NewConn(conn)

	_, err = text.ReadLine()
	if err != nil {
		return false
	}

	text.PrintfLine("USER %s", user)
	_, err = text.ReadLine()
	if err != nil {
		return false
	}

	text.PrintfLine("PASS %s", pass)
	resp, err := text.ReadLine()
	if err != nil {
		return false
	}

	if strings.HasPrefix(resp, "230") {
		fmt.Printf("%s FTP login successful: %s:%s\n", utils.PLUS, user, pass)
		return true
	}

	return false
}

func TryHTTPBasic(user, pass, targetURL string, proxies []string) bool {
	req, _ := http.NewRequest("GET", targetURL, nil)
	req.SetBasicAuth(user, pass)
	req.Header.Set("User-Agent", utils.GetRandomUserAgent(*flags.User_agent))

	var client *http.Client
	if len(proxies) > 0 {
		proxyURL := "socks5://" + proxies[rand.Intn(len(proxies))]
		parsed, _ := url.Parse(proxyURL)
		client = &http.Client{
			Timeout: time.Duration(*flags.Timeout) * time.Second,
			Transport: &http.Transport{
				Proxy:           http.ProxyURL(parsed),
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		}
	} else {
		client = &http.Client{
			Timeout: time.Duration(*flags.Timeout) * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Printf("%s HTTP Basic login successful: %s:%s\n", utils.PLUS, user, pass)
		return true
	}

	return false
}

func TryHTTPForm(user, pass, targetURL string, proxies []string) bool {
	payload := strings.Replace(*flags.FormParams, "^USER^", url.QueryEscape(user), -1)
	payload = strings.Replace(payload, "^PASS^", url.QueryEscape(pass), -1)

	req, _ := http.NewRequest("POST", targetURL, strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", utils.GetRandomUserAgent(*flags.User_agent))

	var client *http.Client
	if len(proxies) > 0 {
		proxyURL := "socks5://" + proxies[rand.Intn(len(proxies))]
		parsed, _ := url.Parse(proxyURL)
		client = &http.Client{
			Timeout: time.Duration(*flags.Timeout) * time.Second,
			Transport: &http.Transport{
				Proxy:           http.ProxyURL(parsed),
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		}
	} else {
		client = &http.Client{
			Timeout: time.Duration(*flags.Timeout) * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	bodyStr := strings.ToLower(string(body))

	successWords := []string{"dashboard", "welcome", "logout", "logged in", "success", "redirect", "location: /"}
	for _, word := range successWords {
		if strings.Contains(bodyStr, word) || (resp.StatusCode == 200 && resp.Request.URL.Path != req.URL.Path) {
			fmt.Printf("%s HTTP Form login successful: %s:%s\n", utils.PLUS, user, pass)
			return true
		}
	}

	return false
}

/*func TryRDP(user, pass, targetURL string, proxies []string) bool {
	fmt.Printf("%s Trying RDP %s:%s on %s\n", utils.ASTERIKS, user, pass, targetURL)

	if len(proxies) > 0 {
		fmt.Printf("%s RDP does not support SOCKS5 — using direct connection\n", minus)
	}

	s := &client.Setting{
		LogLevel: glog.NONE,
	}

	crdp := client.NewClient(targetURL, user, pass, TC_RDP, s)

	if err := crdp.Login(); err != nil {
		fmt.Printf("%s RDP login failed for %s:%s — %v\n", minus, user, pass, err)
		return false
	}

	fmt.Printf("%s RDP login successful: %s:%s\n", utils.PLUS, user, pass)
	return true
}*/

func DetectProtoFromPort(target string) string {
	parts := strings.Split(target, ":")
	if len(parts) != 2 {
		return "telnet"
	}
	port := parts[1]
	switch port {
	case "21":
		return "ftp"
	case "22":
		return "ssh"
	case "23":
		return "telnet"
	case "3389":
		return "rdp"
	case "80", "443", "8080", "8443":
		return "http-form"
	default:
		return "telnet"
	}
}
