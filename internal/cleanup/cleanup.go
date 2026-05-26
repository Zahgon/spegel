package cleanup

import (
	"context"
	"net"
	"net/http"
	"time"
)

func Run(ctx context.Context, addr, configPath string) error { _ = "STUB: not implemented"; return nil }

func Wait(ctx context.Context, probeEndpoint string, period time.Duration, threshold int) error {
	_ = "STUB: not implemented"
	return nil
}

func probeIPs(ctx context.Context, client *http.Client, ips []net.IPAddr, port string) error {
	_ = "STUB: not implemented"
	return nil
}
