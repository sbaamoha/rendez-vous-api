package clinicpatients

import "strings"

// NormalizePhone strips spaces/dashes and normalizes Algerian local numbers to +213…
func NormalizePhone(phone string) string {
	s := strings.TrimSpace(phone)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "+213") {
		return s
	}
	if strings.HasPrefix(s, "00213") {
		return "+213" + s[5:]
	}
	if strings.HasPrefix(s, "0") && len(s) >= 9 {
		return "+213" + s[1:]
	}
	if strings.HasPrefix(s, "213") {
		return "+" + s
	}
	return s
}
