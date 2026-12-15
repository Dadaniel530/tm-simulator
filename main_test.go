package main

import "testing"

func accepts(m *Machine, in string) bool {
	s := NewSim(m, in)
	for !s.Halted {
		s.Step()
	}
	return s.Accepted
}

func TestMachines(t *testing.T) {
	cases := []struct {
		m    *Machine
		in   string
		want bool
	}{
		{machineAnBm(), "", true},
		{machineAnBm(), "aabbb", true},
		{machineAnBm(), "bbb", true},
		{machineAnBm(), "aaa", true},
		{machineAnBm(), "aba", false},
		{machineAnBm(), "ba", false},
		{machineEvenBinary(), "", false},
		{machineEvenBinary(), "0", true},
		{machineEvenBinary(), "1010", true},
		{machineEvenBinary(), "1011", false},
		{machineEvenBinary(), "1", false},
		{machineCat(), "cat", true},
		{machineCat(), "ca", false},
		{machineCat(), "catt", false},
		{machineCat(), "tac", false},
		{machineCat(), "", false},
	}
	for _, c := range cases {
		if got := accepts(c.m, c.in); got != c.want {
			t.Errorf("%s on %q: got %v want %v", c.m.Name, c.in, got, c.want)
		}
	}
}

func TestValidate(t *testing.T) {
	m := machineAnBm()
	if m.Validate("abc") == nil {
		t.Error("expected illegal-symbol error")
	}
	if m.Validate("aaaaaaaaaaaaaaaaaaaaa") == nil { // 21 symbols
		t.Error("expected length error")
	}
	if m.Validate("aaaaaaaaaaaaaaaaaaaa") != nil { // 20 symbols
		t.Error("20 symbols should be valid")
	}
}
