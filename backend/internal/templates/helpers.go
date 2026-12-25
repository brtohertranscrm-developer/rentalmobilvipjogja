package templates

import (
	"fmt"
	"strings"
)

func FormatRupiah(n int) string {
	if n <= 0 {
		return "Rp 0"
	}
	s := fmt.Sprintf("%d", n)
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteByte('.')
		}
	}
	for i := rem; i < len(s); i += 3 {
		out.WriteString(s[i : i+3])
		if i+3 < len(s) {
			out.WriteByte('.')
		}
	}
	return "Rp " + out.String()
}

func JoinLines(items []string) string {
	return strings.Join(items, "\n")
}

func FormatTiersLines(tiers []struct {
	Pax   int
	Price int
	Label string
}) string {
	var lines []string
	for _, t := range tiers {
		lines = append(lines, fmt.Sprintf("%d | %d | %s", t.Pax, t.Price, t.Label))
	}
	return strings.Join(lines, "\n")
}

func LeadStatusBadge(status string) string {
	switch status {
	case "baru":
		return "badge badge-blue"
	case "dihubungi":
		return "badge badge-gold"
	case "booking", "selesai":
		return "badge badge-green"
	case "batal":
		return "badge badge-red"
	default:
		return "badge badge-gray"
	}
}

func previewStyle(url string) string {
	if strings.TrimSpace(url) == "" {
		return "display:none;"
	}
	return ""
}
