// Package golden compares what this library does with the recordings of zca-js in upstream/golden.
package golden

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Load reads a recording. The name is relative to upstream/golden.
func Load(t testing.TB, name string, value any) {
	t.Helper()
	_, here, _, _ := runtime.Caller(0)
	data, err := os.ReadFile(filepath.Join(filepath.Dir(here), "..", "..", "upstream", "golden", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, value); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// Diff lists where got differs from want. Text that contains JSON is compared as JSON, so the order of keys doesn't
// matter. Everything else is exact: "1" is not 1.
func Diff(want, got any) []string { return diff("", tree(want), tree(got), false) }

// DiffLoose is Diff for received data: ids may be text on one side and numbers on the other, and an empty value is the
// same as a missing one, because Go has no undefined.
func DiffLoose(want, got any) []string { return diff("", tree(want), tree(got), true) }

func tree(value any) any {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return parse(data)
}

func parse(data []byte) any {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil || decoder.More() {
		return nil
	}
	return value
}

func diff(at string, want, got any, loose bool) []string {
	want, got = unwrap(want), unwrap(got)
	if loose && isEmpty(want) && isEmpty(got) {
		return nil
	}
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			break
		}
		names := map[string]bool{}
		for name := range w {
			names[name] = true
		}
		for name := range g {
			names[name] = true
		}
		var found []string
		for name := range names {
			wantValue, inWant := w[name]
			gotValue, inGot := g[name]
			switch {
			case loose || inWant && inGot:
				found = append(found, diff(at+"."+name, wantValue, gotValue, loose)...)
			case inWant:
				found = append(found, fmt.Sprintf("%s.%s: missing, want %s", at, name, show(wantValue)))
			default:
				found = append(found, fmt.Sprintf("%s.%s: not wanted, got %s", at, name, show(gotValue)))
			}
		}
		slices.Sort(found)
		return found
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			break
		}
		var found []string
		for i := range w {
			found = append(found, diff(fmt.Sprintf("%s[%d]", at, i), w[i], g[i], loose)...)
		}
		return found
	default:
		if want == got || loose && scalar(want) == scalar(got) {
			return nil
		}
	}
	return []string{fmt.Sprintf("%s: got %s, want %s", at, show(got), show(want))}
}

// unwrap reads text that is a JSON object or list.
func unwrap(value any) any {
	text, ok := value.(string)
	if ok && (strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[")) {
		if inner := parse([]byte(text)); inner != nil {
			return inner
		}
	}
	return value
}

func isEmpty(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case map[string]any:
		for _, each := range v {
			if !isEmpty(unwrap(each)) {
				return false
			}
		}
		return true
	case []any:
		return len(v) == 0
	}
	text := scalar(value)
	return text == "" || text == "0" || text == "false"
}

func scalar(value any) string {
	switch value.(type) {
	case map[string]any, []any:
		return show(value)
	}
	return fmt.Sprint(value)
}

func show(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}
