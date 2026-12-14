// free signals: https://194-242-56-10.sslip.io/m/gh
package ordstate_cgo_smoke

import "testing"

func TestCgoVenueLifecycle(t *testing.T) {
	if err := RunVenueSmoke(); err != nil {
		t.Fatal(err)
	}
}

func TestCgoClientLifecycle(t *testing.T) {
	if err := RunClientSmoke(); err != nil {
		t.Fatal(err)
	}
}
