package middleware

import (
	"net"
	"net/http"
	"strings"
)

// clientIP resuelve la IP del cliente.
//
// Respeta X-Forwarded-For / X-Real-IP porque el sistema corre detras de un
// reverse proxy (Caddy o Nginx) que termina TLS.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	if real := r.Header.Get("X-Real-IP"); real != "" {
		return strings.TrimSpace(real)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ClientIP expone la resolucion de IP a otros middlewares.
func ClientIP(r *http.Request) string { return clientIP(r) }
