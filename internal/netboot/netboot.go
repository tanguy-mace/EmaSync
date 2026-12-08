package netboot

import (
	"context"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"time"

	_ "golang.org/x/crypto/x509roots/fallback"
)

// Init configures a resilient pure-Go DNS resolver when running on Android or
// environments without /etc/resolv.conf, while embedding fallback root CAs.
func Init() {
	dnsEnv := strings.TrimSpace(os.Getenv("EMASYNC_DNS"))
	_, resolvErr := os.Stat("/etc/resolv.conf")
	if dnsEnv == "" && resolvErr == nil {
		return
	}

	var servers []string
	if dnsEnv != "" {
		for _, part := range strings.Split(dnsEnv, ",") {
			s := strings.TrimSpace(part)
			if s == "" {
				continue
			}
			if !strings.Contains(s, ":") {
				s = s + ":53"
			} else if strings.Count(s, ":") > 1 && !strings.HasPrefix(s, "[") {
				s = "[" + s + "]:53"
			}
			servers = append(servers, s)
		}
	}
	servers = append(servers, "1.1.1.1:53", "8.8.8.8:53", "9.9.9.9:53")

	var rr atomic.Uint32
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			d := &net.Dialer{Timeout: 4 * time.Second}
			start := int(rr.Add(1)-1) % len(servers)
			var lastErr error
			for i := 0; i < len(servers); i++ {
				srv := servers[(start+i)%len(servers)]
				conn, err := d.DialContext(ctx, network, srv)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
}
