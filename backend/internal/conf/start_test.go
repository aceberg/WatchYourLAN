package conf

import "testing"

func TestFailClosed(t *testing.T) {
	t.Setenv("WYL_PASSWORD", "")
	t.Setenv("IFACES", "lo")
	t.Setenv("SMTP_HOST", "")
	if _, err := Read(); err == nil {
		t.Fatal("accepted empty password")
	}
	t.Setenv("WYL_PASSWORD", "local-fixture-password")
	if _, err := Read(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SMTP_HOST", "smtp.invalid")
	t.Setenv("SMTP_PASSWORD", "")
	if _, err := Read(); err == nil {
		t.Fatal("accepted missing SMTP credentials")
	}
}
