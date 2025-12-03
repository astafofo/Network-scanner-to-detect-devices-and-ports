package main

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

type Device struct {
	IP       string
	Hostname string
	OpenPorts []int
}

type Scanner struct {
	timeout time.Duration
}

func NewScanner() *Scanner {
	return &Scanner{
		timeout: 2 * time.Second,
	}
}

func (s *Scanner) getLocalNetwork() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.String(), nil
			}
		}
	}

	return "", fmt.Errorf("could not find local network")
}

func (s *Scanner) getNetworkRange(network string) ([]string, error) {
	ip, ipnet, err := net.ParseCIDR(network)
	if err != nil {
		return nil, err
	}

	var ips []string
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); s.incrementIP(ip) {
		ips = append(ips, ip.String())
	}

	return ips, nil
}

func (s *Scanner) incrementIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

func (s *Scanner) pingHost(ip string) bool {
	conn, err := net.DialTimeout("tcp", ip+":80", s.timeout)
	if err == nil {
		conn.Close()
		return true
	}

	conn, err = net.DialTimeout("tcp", ip+":443", s.timeout)
	if err == nil {
		conn.Close()
		return true
	}

	conn, err = net.DialTimeout("tcp", ip+":22", s.timeout)
	if err == nil {
		conn.Close()
		return true
	}

	return false
}

func (s *Scanner) getHostname(ip string) string {
	names, err := net.LookupAddr(ip)
	if err != nil || len(names) == 0 {
		return ""
	}
	return strings.TrimSuffix(names[0], ".")
}

func (s *Scanner) scanPort(ip string, port int, wg *sync.WaitGroup, resultChan chan<- int) {
	defer wg.Done()

	address := fmt.Sprintf("%s:%d", ip, port)
	conn, err := net.DialTimeout("tcp", address, s.timeout)
	if err == nil {
		conn.Close()
		resultChan <- port
	}
}

func (s *Scanner) scanPorts(ip string, ports []int) []int {
	var wg sync.WaitGroup
	resultChan := make(chan int, len(ports))
	var openPorts []int

	for _, port := range ports {
		wg.Add(1)
		go s.scanPort(ip, port, &wg, resultChan)
	}

	wg.Wait()
	close(resultChan)

	for port := range resultChan {
		openPorts = append(openPorts, port)
	}

	return openPorts
}

func (s *Scanner) scanNetwork(network string, portScan bool) ([]Device, error) {
	ips, err := s.getNetworkRange(network)
	if err != nil {
		return nil, err
	}

	var devices []Device
	var wg sync.WaitGroup
	deviceChan := make(chan Device, len(ips))

	for _, ip := range ips {
		wg.Add(1)
		go func(ipAddr string) {
			defer wg.Done()
			if s.pingHost(ipAddr) {
				hostname := s.getHostname(ipAddr)
				var openPorts []int
				if portScan {
					commonPorts := []int{21, 22, 23, 25, 53, 80, 110, 143, 443, 993, 995, 8080, 8443}
					openPorts = s.scanPorts(ipAddr, commonPorts)
				}
				deviceChan <- Device{IP: ipAddr, Hostname: hostname, OpenPorts: openPorts}
			}
		}(ip)
	}

	wg.Wait()
	close(deviceChan)

	for device := range deviceChan {
		devices = append(devices, device)
	}

	return devices, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  network-scanner discover [network]    - Discover devices on network")
		fmt.Println("  network-scanner scan <ip>             - Scan ports on specific IP")
		fmt.Println("  network-scanner full [network]        - Full scan (discover + ports)")
		fmt.Println("\nExamples:")
		fmt.Println("  network-scanner discover 192.168.1.0/24")
		fmt.Println("  network-scanner scan 192.168.1.1")
		fmt.Println("  network-scanner full")
		return
	}

	scanner := NewScanner()
	command := os.Args[1]

	switch command {
	case "discover":
		network := "auto"
		if len(os.Args) > 2 {
			network = os.Args[2]
		}

		var targetNetwork string
		if network == "auto" {
			var err error
			targetNetwork, err = scanner.getLocalNetwork()
			if err != nil {
				fmt.Printf("Error getting local network: %v\n", err)
				return
			}
			fmt.Printf("Scanning local network: %s\n", targetNetwork)
		} else {
			targetNetwork = network
		}

		fmt.Println("Discovering devices...")
		devices, err := scanner.scanNetwork(targetNetwork, false)
		if err != nil {
			fmt.Printf("Error scanning network: %v\n", err)
			return
		}

		fmt.Printf("\nFound %d devices:\n", len(devices))
		fmt.Println("========================================")
		for _, device := range devices {
			hostname := device.Hostname
			if hostname == "" {
				hostname = "Unknown"
			}
			fmt.Printf("IP: %-15s | Hostname: %s\n", device.IP, hostname)
		}

	case "scan":
		if len(os.Args) < 3 {
			fmt.Println("Please provide an IP address to scan")
			return
		}
		ip := os.Args[2]

		fmt.Printf("Scanning ports on %s...\n", ip)
		commonPorts := []int{21, 22, 23, 25, 53, 80, 110, 143, 443, 993, 995, 8080, 8443}
		openPorts := scanner.scanPorts(ip, commonPorts)

		fmt.Printf("\nOpen ports on %s:\n", ip)
		fmt.Println("========================")
		if len(openPorts) == 0 {
			fmt.Println("No common ports found open")
		} else {
			for _, port := range openPorts {
				service := getServiceName(port)
				fmt.Printf("Port %-5d | %s\n", port, service)
			}
		}

	case "full":
		network := "auto"
		if len(os.Args) > 2 {
			network = os.Args[2]
		}

		var targetNetwork string
		if network == "auto" {
			var err error
			targetNetwork, err = scanner.getLocalNetwork()
			if err != nil {
				fmt.Printf("Error getting local network: %v\n", err)
				return
			}
			fmt.Printf("Scanning local network: %s\n", targetNetwork)
		} else {
			targetNetwork = network
		}

	fmt.Println("Performing full network scan with port detection...")
		devices, err := scanner.scanNetwork(targetNetwork, true)
		if err != nil {
			fmt.Printf("Error scanning network: %v\n", err)
			return
		}

		fmt.Printf("\nFound %d devices with open ports:\n", len(devices))
		fmt.Println("========================================")
		for _, device := range devices {
			hostname := device.Hostname
			if hostname == "" {
				hostname = "Unknown"
			}
			fmt.Printf("IP: %-15s | Hostname: %s\n", device.IP, hostname)
			if len(device.OpenPorts) > 0 {
				fmt.Printf("  Open ports: ")
				for i, port := range device.OpenPorts {
					if i > 0 {
						fmt.Print(", ")
					}
					fmt.Printf("%d", port)
				}
				fmt.Println()
			} else {
				fmt.Printf("  No common ports open\n")
			}
			fmt.Println()
		}

	default:
		fmt.Printf("Unknown command: %s\n", command)
	}
}

func getServiceName(port int) string {
	services := map[int]string{
		21:   "FTP",
		22:   "SSH",
		23:   "Telnet",
		25:   "SMTP",
		53:   "DNS",
		80:   "HTTP",
		110:  "POP3",
		143:  "IMAP",
		443:  "HTTPS",
		993:  "IMAPS",
		995:  "POP3S",
		8080: "HTTP-Alt",
		8443: "HTTPS-Alt",
	}

	if service, exists := services[port]; exists {
		return service
	}
	return "Unknown"
}</think>
<arg_key>EmptyFile</arg_key>
<arg_value>false
