package main

import (
	"net"
	"strings"
)

func filterByProtocols(urls []string, f filterConf) []string {
	if len(f.List) == 0 {
		return urls
	}
	filtered := urls[:0]
	for _, u := range urls {
		scheme, _, _ := strings.Cut(u, "://")
		ok := false
		for _, p := range f.List {
			if strings.EqualFold(scheme, p) {
				ok = true
				break
			}
		}
		if f.Allow == ok {
			filtered = append(filtered, u)
		}
	}
	return filtered
}

func countryAllowed(country string, f filterConf) bool {
	if len(f.List) == 0 {
		return true
	}
	ok := false
	for _, c := range f.List {
		if strings.EqualFold(country, c) {
			ok = true
			break
		}
	}
	return f.Allow == ok
}

func parseCIDRs(f filterConf) []*net.IPNet {
	networks := make([]*net.IPNet, len(f.List))
	for i, c := range f.List {
		_, networks[i], _ = net.ParseCIDR(c)
	}
	return networks
}

func cidrAllowed(geoIP4, geoIP6 string, networks []*net.IPNet, allow bool) bool {
	if len(networks) == 0 {
		return true
	}
	ip := net.ParseIP(geoIP4)
	if ip == nil {
		ip = net.ParseIP(geoIP6)
	}
	ok := false
	if ip != nil {
		for _, n := range networks {
			if n != nil && n.Contains(ip) {
				ok = true
				break
			}
		}
	}
	return allow == ok
}

func speedAllowed(speed uint, minBytes uint64) bool {
	return minBytes == 0 || uint64(speed) >= minBytes
}
