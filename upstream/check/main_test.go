package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestVerify(t *testing.T) {
	repo := fstest.MapFS{"api/a.go": {}, "upstream/golden/calls/a.json": {}}
	good := map[string]entry{
		"src/apis/a.ts": {State: ported, Go: "api/a.go", Blob: "1"},
		"src/b.ts":      {State: partly, Go: "api/a.go", Blob: "1", Note: "files are missing"},
		"src/apis/c.ts": {State: todo},
		"src/d.ts":      {State: skipped, Blob: "1", Note: "not needed"},
	}
	if problems := (list{Files: good}).verify(repo); len(problems) != 0 {
		t.Errorf("a good list has problems: %v", problems)
	}
	for name, e := range map[string]entry{
		"missing file":     {State: ported, Go: "api/x.go", Blob: "1", Note: "n"},
		"no hash":          {State: ported, Go: "api/a.go", Note: "n"},
		"no recording":     {State: ported, Go: "api/a.go", Blob: "1"},
		"partly, no note":  {State: partly, Go: "api/a.go", Blob: "1"},
		"skipped, no note": {State: skipped, Blob: "1"},
		"skipped, no hash": {State: skipped, Note: "n"},
		"misspelled state": {State: "portd"},
	} {
		if problems := (list{Files: map[string]entry{"src/apis/z.ts": e}}).verify(repo); len(problems) == 0 {
			t.Errorf("%s: not noticed", name)
		}
	}
}

func TestCompareAndAccept(t *testing.T) {
	l := list{Commit: "old", Files: map[string]entry{
		"src/same.ts":    {State: ported, Go: "a.go", Blob: "1"},
		"src/changed.ts": {State: ported, Go: "a.go", Blob: "1"},
		"src/todo.ts":    {State: todo},
		"src/gone.ts":    {State: ported, Go: "a.go", Blob: "1"},
	}}
	theirs := map[string]string{"src/same.ts": "1", "src/changed.ts": "2", "src/todo.ts": "2", "src/new.ts": "1"}
	report := strings.Join(l.compare(theirs, "next"), "\n")
	if strings.Count(report, "\n") != 2 || !strings.Contains(report, "Changed: [`src/changed.ts`]") ||
		!strings.Contains(report, "New: [`src/new.ts`]") || !strings.Contains(report, "Gone: `src/gone.ts`") {
		t.Errorf("report:\n%s", report)
	}
	if err := l.accept([]string{"src/changed.ts", "src/new.ts"}, theirs, "next"); err != nil || l.Commit != "old" {
		t.Errorf("one change is still open, but the commit is %s (%v)", l.Commit, err)
	}
	if err := l.accept([]string{"src/gone.ts"}, theirs, "next"); err != nil || l.Commit != "next" {
		t.Errorf("everything is accepted, but the commit is %s (%v)", l.Commit, err)
	}
	if l.Files["src/new.ts"].State != todo || l.Files["src/changed.ts"].Blob != "2" || len(l.Files) != 4 {
		t.Errorf("files: %v", l.Files)
	}
	if err := l.accept([]string{"src/typo.ts"}, theirs, "next"); err == nil {
		t.Error("an unknown file was accepted")
	}
}

func TestDiffering(t *testing.T) {
	ours := fstest.MapFS{"calls/a.json": {Data: []byte("1")}, "calls/b.json": {Data: []byte("1")}, "c.json": {Data: []byte("1")}}
	theirs := fstest.MapFS{"calls/a.json": {Data: []byte("1")}, "calls/b.json": {Data: []byte("2")}, "d.json": {Data: []byte("1")}}
	got, err := differing(ours, theirs)
	if err != nil || len(got) != 3 {
		t.Errorf("got %v, %v", got, err)
	}
}
