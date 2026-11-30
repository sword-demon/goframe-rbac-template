package mask

import "strings"

func Phone(value string) string {
	runes := []rune(value)
	if len(runes) <= 7 {
		return maskShort(runes)
	}
	return string(runes[:3]) + "****" + string(runes[len(runes)-4:])
}

func Email(value string) string {
	at := strings.LastIndex(value, "@")
	if at <= 0 {
		if value == "" {
			return ""
		}
		return "***"
	}
	local := []rune(value[:at])
	if len(local) <= 1 {
		return "***" + value[at:]
	}
	return string(local[:1]) + "***" + value[at:]
}

func IDCard(value string) string {
	runes := []rune(value)
	if len(runes) <= 7 {
		return maskShort(runes)
	}
	return string(runes[:3]) + strings.Repeat("*", len(runes)-7) + string(runes[len(runes)-4:])
}

func BankCard(value string) string {
	runes := []rune(value)
	if len(runes) <= 4 {
		return strings.Repeat("*", len(runes))
	}
	return "**** **** **** " + string(runes[len(runes)-4:])
}

func Address(value string) string {
	runes := []rune(value)
	if len(runes) <= 6 {
		return maskShort(runes)
	}
	return string(runes[:6]) + "****"
}

func maskShort(runes []rune) string {
	switch len(runes) {
	case 0:
		return ""
	case 1, 2:
		return strings.Repeat("*", len(runes))
	default:
		return string(runes[:1]) + strings.Repeat("*", len(runes)-2) + string(runes[len(runes)-1:])
	}
}
