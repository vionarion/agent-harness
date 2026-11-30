package tools

import "testing"

func TestSpecs_HaveNames(t *testing.T) {
	cases := []struct {
		name  string
		specF func() string
	}{
		{"read_file", func() string { return (&ReadFile{}).Spec().Name }},
		{"write_file", func() string { return (&WriteFile{}).Spec().Name }},
		{"edit_file", func() string { return (&EditFile{}).Spec().Name }},
		{"bash", func() string { return (&Bash{}).Spec().Name }},
	}
	for _, c := range cases {
		if got := c.specF(); got != c.name {
			t.Errorf("Spec().Name = %q, want %q", got, c.name)
		}
	}
}
