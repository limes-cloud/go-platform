package tieba

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var blockedAssetPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("ff00::/8"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

func newAssetDownloadClient(base *http.Client) (*http.Client, error) {
	transport, ok := base.Transport.(*http.Transport)
	if base.Transport == nil {
		transport = http.DefaultTransport.(*http.Transport)
		ok = true
	}
	if !ok {
		return nil, errors.New("asset HTTP transport must support secure dialing")
	}
	secureTransport := transport.Clone()
	secureTransport.Proxy = nil
	secureTransport.DialContext = dialPublicAssetAddress
	secureTransport.DialTLS = nil
	secureTransport.DialTLSContext = nil
	if secureTransport.TLSClientConfig != nil {
		secureTransport.TLSClientConfig.InsecureSkipVerify = false
	}
	client := &http.Client{
		Transport: secureTransport,
		Timeout:   base.Timeout,
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("asset download redirected too many times")
		}
		return validateAssetDownloadURL(req.Context(), req.URL)
	}
	return client, nil
}

func validateAssetDownloadURL(ctx context.Context, target *url.URL) error {
	if target == nil {
		return errors.New("asset URL is nil")
	}
	if target.Scheme != "https" {
		return fmt.Errorf("asset URL scheme %q is not allowed", target.Scheme)
	}
	if target.User != nil {
		return errors.New("asset URL must not contain user information")
	}
	if target.Hostname() == "" {
		return errors.New("asset URL host is required")
	}
	if port := target.Port(); port != "" && port != "443" {
		return fmt.Errorf("asset URL port %q is not allowed", port)
	}
	_, err := resolvePublicAssetAddresses(ctx, target.Hostname())
	return err
}

func dialPublicAssetAddress(
	ctx context.Context,
	network, address string,
) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	addresses, err := resolvePublicAssetAddresses(ctx, host)
	if err != nil {
		return nil, err
	}
	dialer := net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	var dialErr error
	for _, ip := range addresses {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		dialErr = errors.Join(dialErr, err)
	}
	if dialErr == nil {
		dialErr = errors.New("asset host resolved to no addresses")
	}
	return nil, dialErr
}

func resolvePublicAssetAddresses(ctx context.Context, host string) ([]netip.Addr, error) {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" {
		return nil, errors.New("asset host is required")
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, fmt.Errorf("resolve asset host: %w", err)
	}
	if len(addresses) == 0 {
		return nil, errors.New("asset host resolved to no addresses")
	}
	for _, address := range addresses {
		address = address.Unmap()
		if !isPublicAssetAddress(address) {
			return nil, fmt.Errorf("asset host resolves to blocked address %s", address)
		}
	}
	return addresses, nil
}

func isPublicAssetAddress(address netip.Addr) bool {
	if !address.IsValid() || !address.IsGlobalUnicast() {
		return false
	}
	for _, prefix := range blockedAssetPrefixes {
		if prefix.Contains(address) {
			return false
		}
	}
	return true
}
