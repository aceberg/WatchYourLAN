package arp

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/aceberg/WatchYourLAN/internal/models"
)

func Scan(interfaces []string) (map[string]models.Host, error) {
	found := make(map[string]models.Host)
	for _, iface := range interfaces {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		cmd := exec.CommandContext(ctx, "arp-scan", "-glNx", "-I", iface)
		cmd.Env = []string{"LC_ALL=C"}
		// stdout is the inventory data; stderr is for container logs.
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		cancel()
		if err != nil {
			return nil, fmt.Errorf("arp-scan on %s: %w", iface, err)
		}
		if err := parse(string(out), iface, found); err != nil {
			return nil, err
		}
	}
	return found, nil
}

func parse(output, iface string, found map[string]models.Host) error {
	for _, line := range strings.Split(output, "\n") {
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 {
			return fmt.Errorf("unexpected arp-scan output on %s", iface)
		}
		ip, err := netip.ParseAddr(fields[0])
		if err != nil || !ip.Is4() || !ip.IsGlobalUnicast() && !ip.IsLinkLocalUnicast() {
			return fmt.Errorf("invalid ARP address on %s", iface)
		}
		mac, err := net.ParseMAC(fields[1])
		if err != nil || len(mac) != 6 {
			return fmt.Errorf("invalid MAC on %s", iface)
		}
		found[mac.String()] = models.Host{IP: ip.String(), Mac: mac.String(), Iface: iface, Hw: fields[2], Now: 1}
	}
	return nil
}
