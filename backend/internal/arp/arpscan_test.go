package arp

import (
	"testing"

	"github.com/aceberg/WatchYourLAN/internal/models"
)

func TestParse(t *testing.T) {
	found := map[string]models.Host{}
	if err := parse("192.0.2.3\t00:11:22:33:44:55\tACME\n", "eth0", found); err != nil || found["00:11:22:33:44:55"].Hw != "ACME" {
		t.Fatal(found, err)
	}
	for _, s := range []string{"bad", "192.0.2.3\tinvalid\tx", "invalid\t00:11:22:33:44:55\tx"} {
		if parse(s, "eth0", found) == nil {
			t.Fatal("accepted", s)
		}
	}
}
