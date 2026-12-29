package utils

import (
	"net"
	"testing"
)

func FuzzValidateRequestURLAndIPPolicy(f *testing.F) {
	for _, seed := range []string{
		"http://example.com/path",
		"https://93.184.216.34/",
		"http://127.0.0.1/",
		"http://169.254.169.254/latest/meta-data/",
		"http://user:pass@example.com/",
		"file:///etc/passwd",
		"",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		u, err := ValidateRequestURL(raw)
		if err != nil {
			return
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			t.Fatalf("accepted disallowed scheme %q", u.Scheme)
		}
		if u.User != nil || u.Host == "" {
			t.Fatalf("accepted URL with userinfo or empty host: %q", raw)
		}
		if ip := net.ParseIP(u.Hostname()); ip != nil {
			if (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()) && IsPublicIP(ip) {
				t.Fatalf("non-public IP %s accepted", ip)
			}
		}
	})
}
