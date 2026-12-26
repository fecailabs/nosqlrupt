package detect

import (
	"testing"

	"github.com/fecailabs/nosqlrupt/internal/httpx"
)

func TestCompareStatusImprovement(t *testing.T) {
	base := Signal{Status: 401, Length: 100}
	variant := Signal{Status: 200, Length: 100}
	difference, changed := Compare(base, variant)
	if !changed {
		t.Fatal("status change not detected")
	}
	if difference.Kind != "access-improved" || !difference.Strong {
		t.Fatalf("unexpected difference %+v", difference)
	}
}

func TestCompareStatusChangeNotImprovement(t *testing.T) {
	base := Signal{Status: 200, Length: 100}
	variant := Signal{Status: 404, Length: 100}
	difference, changed := Compare(base, variant)
	if !changed {
		t.Fatal("status change not detected")
	}
	if difference.Kind != "status-change" {
		t.Fatalf("unexpected kind %s", difference.Kind)
	}
}

func TestCompareRedirectChange(t *testing.T) {
	base := Signal{Status: 302, Length: 10, Location: "/login"}
	variant := Signal{Status: 302, Length: 10, Location: "/dashboard"}
	difference, changed := Compare(base, variant)
	if !changed || difference.Kind != "redirect-change" || !difference.Strong {
		t.Fatalf("unexpected difference %+v", difference)
	}
}

func TestCompareLengthShift(t *testing.T) {
	base := Signal{Status: 200, Length: 100}
	variant := Signal{Status: 200, Length: 140}
	difference, changed := Compare(base, variant)
	if !changed || difference.Kind != "length-shift" || difference.Strong {
		t.Fatalf("unexpected difference %+v", difference)
	}
	_, changed = Compare(base, Signal{Status: 200, Length: 105})
	if changed {
		t.Fatal("small length delta should be ignored")
	}
}

func TestCompareIdentical(t *testing.T) {
	base := Signal{Status: 200, Length: 100}
	_, changed := Compare(base, Signal{Status: 200, Length: 100})
	if changed {
		t.Fatal("identical signals reported as different")
	}
}

func TestContainsMarker(t *testing.T) {
	signal := Signal{Body: "welcome dashboard", Location: "/dashboard"}
	if !ContainsMarker(signal, "dashboard") {
		t.Fatal("marker in body or location not found")
	}
	if ContainsMarker(signal, "absent") {
		t.Fatal("missing marker reported present")
	}
	if ContainsMarker(signal, "") {
		t.Fatal("empty marker reported present")
	}
}

func TestFromResponse(t *testing.T) {
	response := &httpx.Response{Status: 302, Body: "hello", Header: httpxHeaders()}
	signal := FromResponse(response)
	if signal.Status != 302 || signal.Length != 5 || signal.Location != "/next" {
		t.Fatalf("unexpected signal %+v", signal)
	}
}

func httpxHeaders() map[string][]string {
	return map[string][]string{"Location": {"/next"}}
}
