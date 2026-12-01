package transport

import (
	"log"
	"net/url"
	"slices"
	"strings"

	"github.com/aceberg/unbox/internal/share"
)

// Headers for Transport struct
type Headers struct {
	Host string `json:"Host"`
}

// Transport for VLESS or Trojan config struct
type Transport struct {
	Type     string   `json:"type"`
	Path     string   `json:"path,omitempty"`
	Head     *Headers `json:"headers,omitempty"`
	ServName string   `json:"service_name,omitempty"`
	IdleTout string   `json:"idle_timeout,omitempty"`
	PingTout string   `json:"ping_timeout,omitempty"`
	Mode     string   `json:"mode,omitempty"`
	Host     string   `json:"host,omitempty"`
}

// Get converts url.Values to Transport struct
func Get(q url.Values) (Transport, bool) {
	var res Transport

	tp := q.Get("type")

	if tp == "tcp" || tp == "" || tp == "raw" {
		return res, false
	}

	allowed := []string{"ws", "quic", "grpc", "httpupgrade", "http", "xhttp", "splithttp"}
	if !slices.Contains(allowed, tp) ||
		(!share.ParseSettings.LxCompat && (tp == "xhttp" || tp == "splithttp")) {
		log.Println("ERROR: unsupported transport type", tp)
		return res, false
	}

	if tp == "quic" {
		res.Type = tp
	}

	if tp == "grpc" {
		res.Type = tp
		res.ServName = q.Get("serviceName")
		res.IdleTout = "15s"
		res.PingTout = "15s"
	}

	if tp == "ws" || tp == "httpupgrade" {
		var head *Headers
		if q.Get("host") != "" {
			head = &Headers{
				Host: q.Get("host"),
			}
		}
		res.Type = tp
		res.Head = head
		res.Path = validateWSPath(q.Get("path"))
	}

	if tp == "http" {
		res.Type = tp
		res.Host = q.Get("host")
		res.Path = validateWSPath(q.Get("path"))
	}

	if tp == "xhttp" || tp == "splithttp" {
		res.Type = "xhttp"
		res.Host = q.Get("host")
		res.Mode = q.Get("mode")
		res.Path = validateWSPath(q.Get("path"))

		allowed = []string{"auto", "packet-up", "stream-up", "stream-one"}
		if !slices.Contains(allowed, res.Mode) {
			res.Mode = "auto"
		}
	}

	return res, true
}

func validateWSPath(path string) string {
	if path == "" {
		return "/"
	}

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// url.PathUnescape checks every %XX escape.
	if _, err := url.PathUnescape(path); err != nil {
		return "/"
	}

	return path
}
