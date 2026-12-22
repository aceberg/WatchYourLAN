package check

import (
	"net"
	"net/netip"
	"testing"
	"time"

	dns "golang.org/x/net/dns/dnsmessage"
)

func TestUnicastQuery(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	client.SetDeadline(time.Now().Add(time.Second))
	go func() {
		var buf [1500]byte
		n, err := server.Read(buf[:])
		var msg dns.Message
		if err != nil || msg.Unpack(buf[:n]) != nil || len(msg.Questions) != 2 || msg.Questions[0].Type != dns.TypePTR {
			return
		}
		msg.Response = true
		msg.Answers = []dns.Resource{{
			Header: dns.ResourceHeader{Name: msg.Questions[0].Name, Class: dns.ClassINET},
			Body:   &dns.PTRResource{PTR: dns.MustNewName("desk.local.")},
		}}
		packet, err := msg.Pack()
		if err == nil {
			server.Write(packet)
		}
	}()
	got := resolve(netip.MustParseAddr("192.0.2.3"), func(q []string) []dns.Resource { return query(client, q) })
	if got != "desk.local" {
		t.Fatal(got)
	}
}

func TestResolve(t *testing.T) {
	ip := netip.MustParseAddr("192.0.2.3")
	ptr := func(q, a string) dns.Resource {
		return dns.Resource{Header: dns.ResourceHeader{Name: dns.MustNewName(q)}, Body: &dns.PTRResource{PTR: dns.MustNewName(a)}}
	}
	got := resolve(ip, func(q []string) []dns.Resource {
		if q[0] != "3.2.0.192.in-addr.arpa." {
			t.Fatal(q)
		}
		return []dns.Resource{ptr(q[0], "not.local.example."), ptr(q[0], "phone.local.")}
	})
	if got != "phone.local" {
		t.Fatal(got)
	}
	for _, match := range []bool{true, false} {
		got = resolve(ip, func(q []string) []dns.Resource {
			if q[0] != "_esphomelib._tcp.local." {
				return []dns.Resource{ptr(serviceList, "_esphomelib._tcp.local.")}
			}
			a := ip.As4()
			if !match {
				a[3]++
			}
			return []dns.Resource{{Header: dns.ResourceHeader{Name: dns.MustNewName("sensor.local.")}, Body: &dns.AResource{A: a}}}
		})
		if (match && got != "sensor.local") || (!match && got != "") {
			t.Fatalf("match %t: %q", match, got)
		}
	}
}
