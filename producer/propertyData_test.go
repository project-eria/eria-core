package eriaproducer

import "testing"

// A binary value ([]byte, an image) is compared by content, not with != (panic)
func TestPropertyDataSetBytes(t *testing.T) {
	p := &PropertyData{valueType: "string"}
	for i, c := range []struct {
		value   interface{}
		changed bool
	}{
		{[]byte{1, 2}, true},
		{[]byte{1, 2}, false},
		{[]byte{1, 3}, true},
		{"text", true},
		{"text", false},
	} {
		if changed, _ := p.Set(c.value); changed != c.changed {
			t.Errorf("step %d: changed = %v, want %v", i, changed, c.changed)
		}
	}
}
