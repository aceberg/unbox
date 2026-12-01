package vless

import (
	"encoding/base64"
	"errors"
	"net/url"
	"strings"

	"github.com/aceberg/unbox/internal/check"
	"github.com/aceberg/unbox/internal/share"
	"github.com/aceberg/unbox/pkg/tls"
	"github.com/aceberg/unbox/pkg/transport"
)

// Parse converts VLESS URL string to struct
func Parse(raw string) (*VLESS, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}

	portInt, err := check.StringToPort(u.Port())
	if err != nil {
		return nil, err
	}

	id := strings.TrimSpace(u.User.Username())
	err = check.ValidateUUID(id)
	if err != nil {
		return nil, err
	}

	q := u.Query()

	res := &VLESS{
		Type:    "vless",
		Tag:     u.Fragment,
		Server:  u.Hostname(),
		Port:    portInt,
		UUID:    id,
		Flow:    q.Get("flow"),
		PackEnc: "xudp",
	}

	if res.Server == "" || res.Port == 0 || res.UUID == "" {
		return nil, errors.New("required field empty in " + raw)
	}

	if res.Flow != "" && res.Flow != "xtls-rprx-vision" {
		return nil, errors.New("unsupported flow: " + res.Flow)
	}

	t, ok := tls.Get(q)
	if ok {
		res.TLS = &t
	}

	tr, ok := transport.Get(q)
	if ok {
		res.Trans = &tr

		if res.Trans.Type == "quic" && res.TLS == nil {
			return nil, errors.New("TLS required for transport type quic: " + raw)
		}
	}

	if share.ParseSettings.LxCompat {
		enc := q.Get("encryption")
		if enc != "" && enc != "none" && validEncryption(enc) {
			res.Encryption = enc
		}
	}

	return res, nil
}

func validEncryption(enc string) bool {
	parts := strings.SplitN(enc, ".", 4)
	if len(parts) != 4 || parts[0] != "mlkem768x25519plus" {
		return false
	}

	if parts[1] != "native" || parts[2] != "0rtt" {
		return false
	}

	key, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}

	if len(key) == 32 {
		return true
	}

	if len(key) != 1184 {
		return false
	}

	// Validate ML-KEM-768 polynomial encoding.
	// First 1152 bytes contain 384 pairs of 12-bit coefficients.
	const q = 3329

	for i := 0; i < 1152; i += 3 {
		c0 := uint16(key[i]) | (uint16(key[i+1]&0x0f) << 8)
		c1 := uint16(key[i+1]>>4) | (uint16(key[i+2]) << 4)

		if c0 >= q || c1 >= q {
			return false
		}
	}

	return true
}
