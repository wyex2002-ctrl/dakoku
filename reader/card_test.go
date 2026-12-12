package main

import "testing"

func TestResponse(t *testing.T) {
	for _, n := range []int{4, 7, 8, 10} {
		b, err := parseID(append(make([]byte, n), 0x90, 0))
		if err != nil || len(b) != n {
			t.Fatal(n)
		}
	}
	for _, b := range [][]byte{nil, {0x90, 0}, {1, 2, 3, 4, 0x63, 0}, {0x90}} {
		if _, err := parseID(b); err == nil {
			t.Fatal("invalid response accepted")
		}
	}
}
func TestReader(t *testing.T) {
	if !sony("Sony RC-S300/P 0") || !sony("SONY FeliCa Port/PaSoRi 4.0 0") || sony("Other Smart Card") {
		t.Fatal("reader selection")
	}
}
