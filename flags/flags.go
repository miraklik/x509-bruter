package flags

import "flag"

var (
	Target       = flag.String("target", "", "Target IP:PORT or URL")
	Proto        = flag.String("proto", "telnet", "Protocol: telnet, http-basic, http-form, ssh, ftp, rdp")
	User_agent   = flag.String("user-agent", "Mozilla/5.0 (Windows; U; Windows NT 5.2; en-US) AppleWebKit/525.19 (KHTML, like Gecko) Chrome/0.3.154.6 Safari/525.19", "Path to user-agent.txt")
	Userlist     = flag.String("users", "", "Path to userlist")
	Passlist     = flag.String("passes", "", "Path to password list")
	Workers      = flag.Int("workers", 12, "Concurrent workers")
	Timeout      = flag.Int("timeout", 8, "Connection timeout in seconds")
	ProxyList    = flag.String("proxies", "", "SOCKS5 proxy list (optional)")
	Output       = flag.String("output", "hits.txt", "Valid credentials output")
	FormParams   = flag.String("form", "", "HTTP form params like 'user=^USER^&pass=^PASS^'")
	Help         = flag.Bool("h", false, "Show this help message")
	ReverseBrute = flag.Bool("reverse", false, "Reverse brute force")
)
