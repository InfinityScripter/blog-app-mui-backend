package middleware

import (
	"net"
	"net/http"
	"strings"
)

// ClientIP returns the first address of X-Forwarded-For. A client can forge it, so it is only for the audit log.
func ClientIP(r *http.Request) string {
	if chain := forwarded(r); len(chain) > 0 {
		return chain[0]
	}

	return peer(r)
}

// TrustedIP returns the address that the last trusted proxy saw. Everything to the left of it comes from the client.
func TrustedIP(r *http.Request, hops int) string {
	if chain := forwarded(r); len(chain) > 0 {
		return chain[max(0, len(chain)-hops)]
	}

	return peer(r)
}

func forwarded(r *http.Request) []string {
	var chain []string

	for part := range strings.SplitSeq(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",") {
		if address := strings.TrimSpace(part); address != "" {
			chain = append(chain, address)
		}
	}

	return chain
}

func peer(r *http.Request) string {
	if address := strings.TrimSpace(r.Header.Get("X-Real-IP")); address != "" {
		return address
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
