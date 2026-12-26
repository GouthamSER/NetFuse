package engine

import (
	"context"
	"net"
	"time"

	"netfuse/internal/nics"
)

// Diagnosis is what one adapter can do on its own.
type Diagnosis struct {
	Internet bool          // TCP connect to a well-known IP worked
	RTT      time.Duration // how long that connect took
	DNS      bool          // a name lookup sent over this adapter worked
	Err      string        // why the connect failed
}

// Diagnose tests one adapter, with sockets pinned to it, so it works whether merging is on or off.
func Diagnose(n nics.Nic) Diagnosis {
	f, ip, network := Fam4, n.IP, "4"
	if ip == nil {
		f, ip, network = Fam6, n.IP6, "6"
	}
	var d Diagnosis
	if ip == nil {
		d.Err = "no IP address"
		return d
	}
	control := nics.ForceEgress(n.Index, f == Fam6)
	for _, target := range probeTargets[f] {
		dialer := net.Dialer{LocalAddr: &net.TCPAddr{IP: ip}, Control: control, Timeout: probeTimeout}
		start := time.Now()
		c, err := dialer.Dial("tcp"+network, target)
		if err != nil {
			d.Err = err.Error()
			continue
		}
		d.Internet, d.RTT, d.Err = true, time.Since(start), ""
		c.Close()
		break
	}
	server := "1.1.1.1:53"
	if f == Fam6 {
		server = "[2606:4700:4700::1111]:53"
	}
	r := net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		dialer := net.Dialer{LocalAddr: &net.UDPAddr{IP: ip}, Control: control}
		return dialer.DialContext(ctx, "udp"+network, server)
	}}
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	_, err := r.LookupHost(ctx, "google.com")
	d.DNS = err == nil
	return d
}

// Verdict says in plain words what the result means.
func (d Diagnosis) Verdict() string {
	switch {
	case d.Internet && d.DNS:
		return "OK"
	case d.Internet:
		return "internet works, but DNS over this adapter fails (public DNS may be blocked by the network)"
	case d.DNS:
		return "DNS works, but connections to port 443 fail: check a firewall or a sign-in page (captive portal)"
	}
	return "no internet: check mobile data or the router, toggle USB tethering, try another cable or port"
}
