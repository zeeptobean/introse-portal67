package auth

import "testing"

func TestPrivateProfileValidation(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*personalProfile)
		valid  bool
	}{
		{"empty", func(*personalProfile) {}, true},
		{"optional fields", func(p *personalProfile) {
			p.Fields["personal_email"] = "user@example.org"
			p.Hidden = []string{"phone"}
		}, true},
		{"invalid email", func(p *personalProfile) { p.Fields["personal_email"] = "someone@" }, false},
		{"managed field", func(p *personalProfile) { p.Fields["full_name"] = "unauthorized" }, false},
		{"duplicate labels", func(p *personalProfile) { p.Custom = []customField{{"Note", "a", "text"}, {" note ", "b", "text"}} }, false},
		{"non-image photo", func(p *personalProfile) { p.Photo = "data:image/png;base64,Zm9v" }, false},
		{"unknown visibility key", func(p *personalProfile) { p.Hidden = []string{"role"} }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := personalProfile{Fields: map[string]string{}, Custom: []customField{}, Hidden: []string{}}
			tt.change(&p)
			if p.valid() != tt.valid {
				t.Fatalf("expected valid=%v", tt.valid)
			}
		})
	}
}
