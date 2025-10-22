package pkg

import "fmt"

func Usage() {
	fmt.Println(`
	╔══════════════════════════════════════════════════════════════════════════════╗
	║                                  X509                                        ║
	║                     Advanced Multi-Protocol Brute Force                      ║
	╠══════════════════════════════════════════════════════════════════════════════╣
	║ Usage:                                                                       ║
	║   x509 -target IP:PORT -users users.txt -passes passes.txt [OPTIONS]         ║
	║                                                                              ║
	║ Required:                                                                    ║
	║   -target string     Target in format IP:PORT or URL (e.g. 192.168.1.100:22) ║
	║   -users  string     Path to username wordlist                               ║
	║   -passes string     Path to password wordlist                               ║
	║                                                                              ║
	║ Protocol:                                                                    ║
	║   -proto string      Protocol: telnet, ssh, ftp, rdp, http-basic, http-form, ║
	║                      auto (default: auto — detects by port)                  ║
	║   -form string       HTTP form params (e.g. 'user=^USER^&pass=^PASS^')       ║
	║                                                                              ║
	║ Performance:                                                                 ║
	║   -w int             Number of concurrent workers (default: 25)              ║
	║   -timeout int       Connection timeout in seconds (default: 5)              ║
	║                                                                              ║
	║ Evasion:                                                                     ║
	║   -proxies string    Path to SOCKS5 proxy list (one per line: ip:port)       ║
	║   -uafile string     Path to custom User-Agent list (3000+ recommended)      ║
	║   -quiet             Suppress console output (only write to file)            ║
	║                                                                              ║
	║ Output:                                                                      ║
	║   -output string     Output file for valid credentials (default: hits.txt)   ║
	║                                                                              ║
	║ Examples:                                                                    ║
	║   x509 -target 10.0.0.50:22 -users u.txt -passes p.txt -w 10                 ║
	║   x509 -target https://login.corp.com -proto http-form \                     ║
	║        -form "username=^USER^&password=^PASS^" -uafile agents.txt            ║
	║   x509 -target 192.168.110.100:3389 -proto rdp -passes rockyou.txt \         ║
	║        -proxies socks.txt -quiet                                             ║
	║                                                                              ║
	║ Notes:                                                                       ║
	║   • Auto-detects protocol from port if -proto auto or omitted                ║
	║   • Validates port openness before brute-forcing                             ║
	║   • Randomizes User-Agent, delays, and proxy rotation                        ║
	║   • Built for stealth, speed, and maximum impact                             ║
	╚══════════════════════════════════════════════════════════════════════════════╝
	`)
}
