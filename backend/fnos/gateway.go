package fnos

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Config struct {
	Enabled bool
	Socket  string
	Prefix  string
}

type Listener struct {
	net.Listener
	TrustedGateway bool
}

type gatewayContextKey struct{}

func IsGatewayRequest(ctx context.Context) bool { return ctx.Value(gatewayContextKey{}) == true }

// defaultTCPListenHosts 返回默认允许直连监听的 IPv4 地址：本机回环 + 本机各网卡
// 上的局域网 IPv4（私有地址、链路本地地址、100.64.0.0/10 运营商级共享地址）。
// 飞牛应用中心审核要求：默认不能用 IPv6 全地址通配监听，否则设备带公网 IPv6 时端口外露。
func defaultTCPListenHosts() []string {
	hosts := []string{"127.0.0.1"}
	seen := map[string]bool{"127.0.0.1": true}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return hosts
	}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip4 := ipnet.IP.To4()
		if ip4 == nil || !isLANIPv4(ip4) {
			continue
		}
		s := ip4.String()
		if seen[s] {
			continue
		}
		seen[s] = true
		hosts = append(hosts, s)
	}
	sort.Strings(hosts[1:])
	return hosts
}

func isLANIPv4(ip net.IP) bool {
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	if ip4.IsLoopback() || ip4.IsPrivate() || ip4.IsLinkLocalUnicast() {
		return true
	}
	return ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127
}

// ListenHost：host 留空只绑本机回环 + 局域网 IPv4（tcp4，不监听 IPv6 全地址）；
// 显式 0.0.0.0 才恢复全部地址（含 IPv6，公网可达）；127.0.0.1 仅本机。
func ListenHost(host, port string, cfg Config) ([]Listener, error) {
	var listeners []Listener
	closeAll := func() {
		for _, l := range listeners {
			_ = l.Listener.Close()
		}
	}
	host = strings.TrimSpace(host)
	if host == "" {
		for _, h := range defaultTCPListenHosts() {
			l, err := net.Listen("tcp4", net.JoinHostPort(h, port))
			if err != nil {
				closeAll()
				return nil, err
			}
			listeners = append(listeners, Listener{Listener: l})
		}
	} else {
		l, err := net.Listen("tcp", net.JoinHostPort(host, port))
		if err != nil {
			return nil, err
		}
		listeners = append(listeners, Listener{Listener: l})
	}
	if !cfg.Enabled {
		return listeners, nil
	}
	if cfg.Socket == "" {
		closeAll()
		return nil, fmt.Errorf("-fnos-app requires -gateway-socket")
	}
	if !strings.HasPrefix(cfg.Prefix, "/app/") {
		closeAll()
		return nil, fmt.Errorf("-gateway-prefix must begin with /app/")
	}
	if err := os.MkdirAll(filepath.Dir(cfg.Socket), 0755); err != nil {
		closeAll()
		return nil, err
	}
	if err := os.Remove(cfg.Socket); err != nil && !os.IsNotExist(err) {
		closeAll()
		return nil, err
	}
	socketListener, err := net.Listen("unix", cfg.Socket)
	if err != nil {
		closeAll()
		return nil, err
	}
	return append(listeners, Listener{Listener: socketListener, TrustedGateway: true}), nil
}

func NewHTTPServer(handler http.Handler, trusted bool) *http.Server {
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	if trusted {
		server.ConnContext = func(ctx context.Context, _ net.Conn) context.Context {
			return context.WithValue(ctx, gatewayContextKey{}, true)
		}
	}
	return server
}
