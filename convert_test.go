package query

import "testing"

// TestToInt64 checks the types drivers return are converted, and others give an error
func TestToInt64(t *testing.T) {
	tests := []struct {
		value    interface{}
		expected int64
		ok       bool
	}{
		{int64(5), 5, true},
		{5, 5, true},
		{5.9, 5, true},
		{"5", 5, true},
		{"5.9", 5, true},
		{"x", 0, false},
		{nil, 0, false},
		{true, 0, false},
	}

	for _, test := range tests {
		got, err := toInt64(test.value)
		if (err == nil) != test.ok || got != test.expected {
			t.Errorf("toInt64(%#v) = %d, %v expected %d ok:%t", test.value, got, err, test.expected, test.ok)
		}
	}
}
