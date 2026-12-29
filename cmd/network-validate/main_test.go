package main

import "testing"

func TestValidateNetwork(t *testing.T) {
	valid := []string{
		"192.0.2.1",
		"198.51.100.0/24",
		"66.232.20.0/23",
		"8.0.0.0/8",
		"2001:db8::/32",
		"2606:4700::1",
		"2606:4700::/32",
	}
	invalid := map[string]string{
		"":                 "empty",
		"foo":              "not an address",
		"300.1.1.1":        "bad octet",
		"1.2.3.4/33":       "bad prefix length",
		"0.0.0.0/0":        "whole IPv4 space",
		"::/0":             "whole IPv6 space",
		"10.0.0.0/8":       "private",
		"192.168.1.1":      "private",
		"172.16.0.0/12":    "private",
		"fd00::/8":         "unique local",
		"127.0.0.1":        "loopback",
		"169.254.1.1":      "link local",
		"fe80::1%eth0":     "zoned link local",
		"224.0.0.1":        "multicast",
		"255.255.255.255":  "broadcast",
		"66.232.20.0/2":    "typo for /23",
		"66.232.20.1/23":   "host bits set",
		"8.0.0.0/7":        "wider than /8",
		"2001::/16":        "wider than /32",
		"::ffff:8.8.8.8":   "IPv4-mapped",
		"2606:4700::1/129": "bad prefix length",
	}
	for _, s := range valid {
		if err := validateNetwork(s); err != nil {
			t.Errorf("%q: want valid, got %v", s, err)
		}
	}
	for s, why := range invalid {
		if err := validateNetwork(s); err == nil {
			t.Errorf("%q (%s): want error, got nil", s, why)
		}
	}
}
