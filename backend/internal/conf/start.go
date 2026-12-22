package conf

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Address                                string
	Password                               string
	Interfaces                             []string
	Interval, Retention                    time.Duration
	SMTPHost, From, To, User, SMTPPassword string
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Read() (Config, error) {
	c := Config{
		Address:      net.JoinHostPort(env("HOST", "127.0.0.1"), env("PORT", "8840")),
		Password:     os.Getenv("WYL_PASSWORD"),
		Interfaces:   strings.Fields(os.Getenv("IFACES")),
		SMTPHost:     os.Getenv("SMTP_HOST"),
		From:         os.Getenv("MAIL_FROM"),
		To:           os.Getenv("MAIL_TO"),
		User:         os.Getenv("SMTP_USER"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
	}
	if len(c.Password) < 16 {
		return c, fmt.Errorf("WYL_PASSWORD must have at least 16 bytes")
	}
	if len(c.Interfaces) == 0 {
		return c, fmt.Errorf("set IFACES to a LAN interface")
	}
	for _, name := range c.Interfaces {
		if _, err := net.InterfaceByName(name); err != nil {
			return c, err
		}
	}
	seconds, err := strconv.Atoi(env("TIMEOUT", "60"))
	if err != nil || seconds < 10 || seconds > 86400 {
		return c, fmt.Errorf("TIMEOUT must be 10..86400 seconds")
	}
	hours, err := strconv.Atoi(env("TRIM_HIST", "8760"))
	if err != nil || hours < 1 || hours > 87600 {
		return c, fmt.Errorf("TRIM_HIST must be 1..87600 hours")
	}
	c.Interval = time.Duration(seconds) * time.Second
	c.Retention = time.Duration(hours) * time.Hour
	if c.SMTPHost != "" && (c.User == "" || c.SMTPPassword == "" || c.From == "" || c.To == "" || strings.ContainsAny(c.From+c.To, "\r\n")) {
		return c, fmt.Errorf("SMTP_HOST requires SMTP_USER, SMTP_PASSWORD, MAIL_FROM and MAIL_TO")
	}
	return c, nil
}
