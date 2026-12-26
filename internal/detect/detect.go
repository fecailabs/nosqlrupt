package detect

import (
	"fmt"
	"strings"

	"github.com/fecailabs/nosqlrupt/internal/httpx"
)

type Signal struct {
	Status   int
	Length   int
	Location string
	Body     string
}

func FromResponse(response *httpx.Response) Signal {
	return Signal{
		Status:   response.Status,
		Length:   len(response.Body),
		Location: response.Header.Get("Location"),
		Body:     response.Body,
	}
}

type Difference struct {
	Kind   string
	Reason string
	Strong bool
}

func Compare(base, variant Signal) (Difference, bool) {
	if variant.Status != base.Status {
		kind := "status-change"
		if improved(base.Status, variant.Status) {
			kind = "access-improved"
		}
		return Difference{
			Kind:   kind,
			Reason: fmt.Sprintf("status %d to %d", base.Status, variant.Status),
			Strong: category(base.Status) != category(variant.Status),
		}, true
	}
	if variant.Location != base.Location {
		return Difference{
			Kind:   "redirect-change",
			Reason: fmt.Sprintf("location %q to %q", base.Location, variant.Location),
			Strong: true,
		}, true
	}
	if variant.Length != base.Length && shifted(base.Length, variant.Length) {
		return Difference{
			Kind:   "length-shift",
			Reason: fmt.Sprintf("length %d to %d", base.Length, variant.Length),
			Strong: false,
		}, true
	}
	return Difference{}, false
}

func ContainsMarker(signal Signal, marker string) bool {
	if marker == "" {
		return false
	}
	return strings.Contains(signal.Body, marker) || strings.Contains(signal.Location, marker)
}

func category(status int) string {
	switch {
	case status >= 500:
		return "5xx"
	case status >= 400:
		return "4xx"
	case status >= 300:
		return "3xx"
	case status >= 200:
		return "2xx"
	default:
		return "1xx"
	}
}

func improved(base, variant int) bool {
	baseBlocked := base >= 400 || base >= 300
	variantAllowed := variant >= 200 && variant < 300
	return baseBlocked && variantAllowed
}

func shifted(base, variant int) bool {
	if base <= 0 {
		return variant > 0
	}
	delta := variant - base
	if delta < 0 {
		delta = -delta
	}
	return delta*5 > base
}

func Abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
