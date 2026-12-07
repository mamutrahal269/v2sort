package utils

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mamutrahal269/v2sort/proxy"
)

func FmtFragment(
	url string,
	geo proxy.Geo,
	metrics []proxy.ConnMetrics,
	speed uint,
	template string,
) string {
	if template == "" {
		return url
	}

	avgTime := time.Duration(0)
	for _, m := range metrics {
		avgTime += m.TotalTime
	}
	if len(metrics) > 0 {
		avgTime /= time.Duration(len(metrics))
	}

	replacer := strings.NewReplacer(
		"%ipv4%", orNA(geo.IPv4),
		"%ipv6%", orNA(geo.IPv6),
		"%country%", orNA(geo.Country),
		"%speed%", fmt.Sprintf("%d", speed/1000/1000),
		"%ping%", fmtAvgTime(avgTime),
	)
	fragment := replacer.Replace(template)
	scheme, part, _ := strings.Cut(url, "://")

	if scheme == "vmess" {
		decoded := DecodeBase64(part)
		if decoded != nil {
			var vmess map[string]any
			if err := json.Unmarshal(decoded, &vmess); err == nil {
				vmess["ps"] = fragment
				data, _ := json.Marshal(vmess)
				return "vmess://" + base64.StdEncoding.EncodeToString(data)
			}
		}
	}

	hashIdx := strings.LastIndex(url, "#")
	if hashIdx == -1 {
		return url + "#" + fragment
	}
	return url[:hashIdx] + "#" + fragment
}

func fmtAvgTime(d time.Duration) string {
	switch {
	case d >= time.Second:
		return fmt.Sprintf("%.1fs", d.Seconds())
	case d >= time.Millisecond:
		return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
	default:
		return fmt.Sprintf("%.1fµs", float64(d)/float64(time.Microsecond))
	}
}

func orNA(s string) string {
	if s == "" {
		return "N/A"
	}
	return s
}
