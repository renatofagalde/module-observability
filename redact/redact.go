package redact

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

var (
	rePassword    = regexp.MustCompile(`(?i)"password"\s*:\s*".*?"`)
	reAccessToken = regexp.MustCompile(`(?i)"access_token"\s*:\s*".*?"`)
	reToken       = regexp.MustCompile(`(?i)"token"\s*:\s*".*?"`)
	reSecret      = regexp.MustCompile(`(?i)"secret"\s*:\s*".*?"`)
)

func Headers(headers map[string][]string, masked []string) map[string]any {
	mask := make(map[string]bool, len(masked))
	for _, h := range masked {
		mask[strings.ToLower(strings.TrimSpace(h))] = true
	}

	out := make(map[string]any, len(headers))
	for k, v := range headers {
		if mask[strings.ToLower(k)] {
			out[k] = "***"
		} else {
			out[k] = v
		}
	}
	return out
}

func Body(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}

	var obj any
	if json.Unmarshal(raw, &obj) == nil {
		b, _ := json.Marshal(obj)
		s := string(b)
		s = rePassword.ReplaceAllString(s, `"password":"***"`)
		s = reAccessToken.ReplaceAllString(s, `"access_token":"***"`)
		s = reToken.ReplaceAllString(s, `"token":"***"`)
		s = reSecret.ReplaceAllString(s, `"secret":"***"`)

		var obj2 any
		_ = json.Unmarshal([]byte(s), &obj2)
		return obj2
	}

	s := string(bytes.TrimSpace(raw))
	s = rePassword.ReplaceAllString(s, `"password":"***"`)
	s = reAccessToken.ReplaceAllString(s, `"access_token":"***"`)
	s = reToken.ReplaceAllString(s, `"token":"***"`)
	s = reSecret.ReplaceAllString(s, `"secret":"***"`)
	return s
}
