package main

import (
	"fmt"
	"net"
	"os"

	"gopkg.in/yaml.v3"
)

type Program struct {
	Name    string   `yaml:"name"`
	URL     string   `yaml:"url"`
	Bounty  bool     `yaml:"bounty"`
	Domains []string `yaml:"domains"`
	Network []string `yaml:"network"`
}
type Root struct {
	Programs []Program `yaml:"programs"`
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

	var r Root
	if err := yaml.NewDecoder(f).Decode(&r); err != nil {
		fmt.Printf("yaml decode error: %v\n", err)
		os.Exit(1)
	}

	var bad []string
	for _, p := range r.Programs {
		for _, n := range p.Network {
			if n == "" {
				continue
			}
			if ip := net.ParseIP(n); ip != nil {
				continue
			}
			if _, _, err := net.ParseCIDR(n); err == nil {
				continue
			}
			bad = append(bad, fmt.Sprintf("%s -> %s", p.Name, n))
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
