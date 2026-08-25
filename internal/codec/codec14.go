package codec

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

const codec14Magic = "CT14"

func EncodeWire14(kv map[string]string) ([]byte, error) {
	if kv == nil {
		return nil, fmt.Errorf("codec14: nil map")
	}
	var buf bytes.Buffer
	buf.WriteString(codec14Magic)
	buf.WriteByte(':')
	buf.WriteString(strconv.Itoa(len(kv)))
	buf.WriteByte('\n')
	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	for _, k := range keys {
		v := kv[k]
		if err := validateKey14(k); err != nil {
			return nil, err
		}
		buf.WriteString(k)
		buf.WriteByte('=')
		buf.WriteString(escapeValue14(v))
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}

func DecodeWire14(p []byte) (map[string]string, error) {
	if len(p) == 0 {
		return map[string]string{}, nil
	}
	s := string(p)
	if !strings.HasPrefix(s, codec14Magic+":") {
		return nil, fmt.Errorf("codec14: bad magic")
	}
	rest := s[len(codec14Magic)+1:]
	nl := strings.IndexByte(rest, '\n')
	if nl < 0 {
		return nil, fmt.Errorf("codec14: missing header")
	}
	count, err := strconv.Atoi(rest[:nl])
	if err != nil {
		return nil, fmt.Errorf("codec14: bad count")
	}
	out := make(map[string]string, count)
	for _, line := range strings.Split(rest[nl+1:], "\n") {
		if line == "" {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		out[line[:eq]] = unescapeValue14(line[eq+1:])
	}
	return out, nil
}

func validateKey14(k string) error {
	if k == "" {
		return fmt.Errorf("codec14: empty key")
	}
	if strings.ContainsAny(k, "\n\r\x00") {
		return fmt.Errorf("codec14: illegal key")
	}
	for _, r := range k {
		if !unicode.IsPrint(r) && r != '.' && r != '_' && r != '-' {
			return fmt.Errorf("codec14: non-printable in key")
		}
	}
	return nil
}

func escapeValue14(v string) string {
	if strings.IndexFunc(v, func(r rune) bool {
		return r == '\n' || r == '\r' || r == '='
	}) >= 0 {
		return "b64:" + base64.StdEncoding.EncodeToString([]byte(v))
	}
	return v
}

func unescapeValue14(v string) string {
	if strings.HasPrefix(v, "b64:") {
		b, err := base64.StdEncoding.DecodeString(v[4:])
		if err != nil {
			return v
		}
		return string(b)
	}
	return v
}

func HexDigest14(b []byte) string {
	return hex.EncodeToString(b)
}

func MergeMaps14(base, overlay map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(overlay))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		out[k] = v
	}
	return out
}

func FilterPrefix14(kv map[string]string, prefix string) map[string]string {
	out := make(map[string]string)
	for k, v := range kv {
		if strings.HasPrefix(k, prefix) {
			out[k] = v
		}
	}
	return out
}
