package check

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"time"
	"unicode"

	dns "golang.org/x/net/dns/dnsmessage"
)

const serviceList = "_services._dns-sd._udp.local."

func DNS(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil || !addr.Is4() || addr.IsLoopback() || addr.IsUnspecified() || addr.IsMulticast() {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if names, err := net.DefaultResolver.LookupAddr(ctx, ip); err == nil && len(names) > 0 {
		return strings.TrimSuffix(names[0], ".")
	}
	// Direct unicast mDNS (RFC 6762 §5.5), not a multicast listener.
	peer, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(addr, 5353)))
	if err != nil {
		return ""
	}
	defer peer.Close()
	if err := peer.SetDeadline(time.Now().Add(time.Second)); err != nil {
		return ""
	}
	return resolve(addr, func(names []string) []dns.Resource { return query(peer, names) })
}

func query(peer net.Conn, names []string) []dns.Resource {
	var msg dns.Message
	for _, s := range names {
		name, err := dns.NewName(s)
		if err != nil {
			return nil
		}
		msg.Questions = append(msg.Questions, dns.Question{Name: name, Type: dns.TypePTR, Class: dns.ClassINET})
	}
	packet, err := msg.Pack()
	if err != nil {
		return nil
	}
	if _, err = peer.Write(packet); err != nil {
		return nil
	}
	var buf [9000]byte
	n, err := peer.Read(buf[:])
	var reply dns.Message
	if err != nil || reply.Unpack(buf[:n]) != nil || !reply.Response || reply.RCode != dns.RCodeSuccess {
		return nil
	}
	return append(reply.Answers, reply.Additionals...)
}

func local(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".local.") && strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}

func resolve(ip netip.Addr, ask func([]string) []dns.Resource) string {
	v := ip.As4()
	reverse := fmt.Sprintf("%d.%d.%d.%d.in-addr.arpa.", v[3], v[2], v[1], v[0])
	var services []string
	for _, r := range ask([]string{reverse, serviceList}) {
		ptr, ok := r.Body.(*dns.PTRResource)
		if !ok || !local(ptr.PTR.String()) {
			continue
		}
		alias := ptr.PTR.String()
		switch strings.ToLower(r.Header.Name.String()) {
		case reverse:
			return strings.TrimSuffix(alias, ".")
		case serviceList:
			if len(services) < 8 && (strings.HasSuffix(alias, "._tcp.local.") || strings.HasSuffix(alias, "._udp.local.")) {
				services = append(services, alias)
			}
		}
	}
	// ESPHome can advertise its address in service replies but omit a reverse PTR.
	if len(services) > 0 {
		for _, r := range ask(services) {
			a, ok := r.Body.(*dns.AResource)
			name := r.Header.Name.String()
			if ok && a.A == ip.As4() && local(name) {
				return strings.TrimSuffix(name, ".")
			}
		}
	}
	return ""
}
