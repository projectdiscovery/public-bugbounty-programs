package main

import (
	"fmt"
	"net/netip"
	"os"
	"strings"

	"github.com/projectdiscovery/public-bugbounty-programs/internal/data"
	"gopkg.in/yaml.v3"
)

// Narrowest allowed prefix lengths. Anything wider is almost certainly a typo
// (e.g. /2 for /23) and would put networks the program doesn't own in scope.
const (
	minBitsV4 = 8
	minBitsV6 = 32
)

// validateNetwork returns nil if entry is a single public address or a
// canonical prefix of public address space no wider than /8 (IPv4) or /32 (IPv6).
func validateNetwork(entry string) error {
	var p netip.Prefix
	if strings.Contains(entry, "/") {
		var err error
		if p, err = netip.ParsePrefix(entry); err != nil {
			return fmt.Errorf("not an IP or CIDR: %w", err)
		}
		if p != p.Masked() {
			return fmt.Errorf("host bits set, did you mean %s?", p.Masked())
		}
	} else {
		a, err := netip.ParseAddr(entry)
		if err != nil {
			return fmt.Errorf("not an IP or CIDR: %w", err)
		}
		if a.Zone() != "" {
			return fmt.Errorf("zoned address not allowed")
		}
		p = netip.PrefixFrom(a, a.BitLen())
	}

	a := p.Addr()
	if a.Is4In6() {
		return fmt.Errorf("use the plain IPv4 form")
	}
	if !a.IsGlobalUnicast() || a.IsPrivate() {
		return fmt.Errorf("not a public unicast address")
	}
	minBits := minBitsV4
	if a.Is6() {
		minBits = minBitsV6
	}
	if p.Bits() < minBits {
		return fmt.Errorf("prefix /%d is wider than /%d", p.Bits(), minBits)
	}
	return nil
}

func main() {
	f, err := os.Open("src/data.yaml")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer func() {
		_ = f.Close()
	}()

	var d data.Data
	if err := yaml.NewDecoder(f).Decode(&d); err != nil {
		fmt.Printf("yaml decode error: %v\n", err)
		os.Exit(1)
	}

	var bad []string
	for _, p := range d.Programs {
		for _, n := range p.Network {
			if err := validateNetwork(n); err != nil {
				bad = append(bad, fmt.Sprintf("%s -> %q: %v", p.Name, n, err))
			}
		}
	}
	if len(bad) > 0 {
		fmt.Println("Invalid network entries:")
		for _, b := range bad {
			fmt.Println(" -", b)
		}
		os.Exit(2)
	}
}
