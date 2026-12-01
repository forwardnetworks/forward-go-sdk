package main

import "testing"

// The pins file must name the pin once: with two stable= lines the generator would otherwise read whichever came last,
// while the root test's header check (published.StablePin) refuses the same file, so the two would disagree.
func TestReadPinRefusesAMissingADuplicateOrAnEmptyPin(t *testing.T) {
	if got, err := readPin([]byte("# pins\nprimary=aaa\nstable=bbb # 26.11\n"), "stable"); err != nil || got != "bbb" {
		t.Fatalf("one stable= line: got %q, %v; want bbb", got, err)
	}
	for name, data := range map[string]string{
		"missing":   "primary=aaa\n",
		"duplicate": "stable=aaa\nstable=bbb\n",
		"empty":     "stable=\n",
		"commented": "# stable=aaa\n",
	} {
		if got, err := readPin([]byte(data), "stable"); err == nil {
			t.Errorf("%s: readPin returned %q and no error", name, got)
		}
	}
}
