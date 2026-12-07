package utils

import (
	"net"
	"strings"
)

func FilterByProtocols(urls []string, allow bool, list []string) []string {
	if len(list) == 0 {
		return urls
	}
	filtered := urls[:0]
	for _, u := range urls {
		scheme, _, _ := strings.Cut(u, "://")
		ok := false
		for _, p := range list {
			if strings.EqualFold(scheme, p) {
				ok = true
				break
			}
		}
		if allow == ok {
			filtered = append(filtered, u)
		}
	}
	return filtered
}

func CountryAllowed(country string, allow bool, list []string) bool {
	if len(list) == 0 {
		return true
	}
	ok := false
	for _, c := range list {
		if strings.EqualFold(country, c) {
			ok = true
			break
		}
	}
	return allow == ok
}

func ParseCIDRs(list []string) []*net.IPNet {
	networks := make([]*net.IPNet, len(list))
	for i, c := range list {
		_, networks[i], _ = net.ParseCIDR(c)
	}
	return networks
}

func CIDRAllowed(geoIP4, geoIP6 string, networks []*net.IPNet, allow bool) bool {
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

func SpeedAllowed(speed uint, minBytes uint64) bool {
	return minBytes == 0 || uint64(speed) >= minBytes
}
