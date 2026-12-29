package golden

import "testing"

func TestDiff(t *testing.T) {
	type object = map[string]any
	for _, test := range []struct {
		name         string
		want, got    any
		exact, loose int
	}{
		{"same", object{"a": 1, "b": []int{1}}, object{"b": []int{1}, "a": 1}, 0, 0},
		{"keys in text in another order", object{"a": `{"x":1,"y":2}`}, object{"a": `{"y":2,"x":1}`}, 0, 0},
		{"text and number", object{"a": 1}, object{"a": "1"}, 1, 0},
		{"missing", object{"a": 1}, object{}, 1, 1},
		{"missing but empty", object{"a": 0, "b": nil}, object{}, 2, 0},
		{"invented", object{}, object{"a": 1}, 1, 1},
		{"other value", object{"a": "x"}, object{"a": "y"}, 1, 1},
		{"other length", []int{1, 2}, []int{1}, 1, 1},
		{"large ids", object{"a": "999000000000000001"}, object{"a": "999000000000000002"}, 1, 1},
	} {
		if got := len(Diff(test.want, test.got)); got != test.exact {
			t.Errorf("%s: %d differences, want %d", test.name, got, test.exact)
		}
		if got := len(DiffLoose(test.want, test.got)); got != test.loose {
			t.Errorf("%s, loose: %d differences, want %d", test.name, got, test.loose)
		}
	}
}
