package tailnet

import "testing"

func TestStoreLoadsNoState(t *testing.T) {
	s := newStore(nil)
	s.load(nil)
	if err := s.WriteState("profile", []byte("value")); err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadState("profile")
	if err != nil || string(got) != "value" {
		t.Fatalf("state = %q, %v", got, err)
	}
}
