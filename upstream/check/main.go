// Command check compares the list of zca-js files in upstream/files.json with this repo and with a zca-js checkout.
//
//	go run ./upstream/check                                  is the list right? (offline)
//	go run ./upstream/check -src ../zca-js                   what changed in zca-js since we ported it?
//	go run ./upstream/check -src ../zca-js -recorded /tmp/r  and which recordings differ from ours?
//	go run ./upstream/check -src ../zca-js -accept src/a.ts  that change is ported: remember the new version
//
// It prints a report in Markdown and exits with 1 if something differs.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const zcaJS = "https://github.com/RFS-ADRENO/zca-js"

// The states of a file.
const (
	ported  = "ported"
	partly  = "partly" // Note says what is missing.
	todo    = "todo"
	skipped = "skipped" // Note says why.
)

type entry struct {
	State string `json:"state"`
	// Go is our file, or several separated by a space.
	Go string `json:"go,omitempty"`
	// Blob is the git hash of the zca-js file that we ported or decided to skip.
	Blob string `json:"blob,omitempty"`
	Note string `json:"note,omitempty"`
}

type list struct {
	// Commit is the zca-js commit we match.
	Commit string           `json:"commit"`
	Files  map[string]entry `json:"files"`
}

// verify checks the list against this repo.
func (l list) verify(repo fs.FS) []string {
	var problems []string
	problem := func(name, format string, args ...any) {
		problems = append(problems, fmt.Sprintf("`%s`: ", name)+fmt.Sprintf(format, args...))
	}
	for _, name := range slices.Sorted(maps.Keys(l.Files)) {
		e := l.Files[name]
		switch e.State {
		case ported, partly:
			for _, file := range strings.Fields(e.Go) {
				if _, err := fs.Stat(repo, file); err != nil {
					problem(name, "our file %s is missing", file)
				}
			}
			if e.Go == "" || e.Blob == "" {
				problem(name, "%s needs our file and the hash", e.State)
			}
			call, isCall := strings.CutPrefix(name, "src/apis/")
			if isCall && e.Note == "" {
				if _, err := fs.Stat(repo, "upstream/golden/calls/"+strings.TrimSuffix(call, ".ts")+".json"); err != nil {
					problem(name, "ported without a recording; add upstream/cases/calls, or a note that says how it is tested")
				}
			}
		case todo:
		case skipped:
			if e.Blob == "" {
				problem(name, "skipped needs the hash")
			}
		default:
			problem(name, "unknown state %q", e.State)
		}
		if e.Note == "" && (e.State == partly || e.State == skipped) {
			problem(name, "%s needs a note", e.State)
		}
	}
	return problems
}

// compare says what differs between the list and the files of a checkout (name to hash).
func (l list) compare(theirs map[string]string, commit string) []string {
	var changes []string
	for _, name := range slices.Sorted(maps.Keys(theirs)) {
		e, known := l.Files[name]
		link := fmt.Sprintf("[`%s`](%s/blob/%s/%s)", name, zcaJS, commit, name)
		switch {
		case !known:
			changes = append(changes, "New: "+link)
		case e.State != todo && e.Blob != theirs[name]:
			changes = append(changes, fmt.Sprintf("Changed: %s ([changes](%s/commits/%s/%s)), ours: `%s`", link, zcaJS, commit, name, e.Go))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(l.Files)) {
		if _, ok := theirs[name]; !ok {
			changes = append(changes, "Gone: `"+name+"`")
		}
	}
	return changes
}

// accept notes the new hash of files whose change is ported. Unknown files are added as todo.
func (l *list) accept(names []string, theirs map[string]string, commit string) error {
	for _, name := range names {
		blob, exists := theirs[name]
		e, known := l.Files[name]
		switch {
		case !exists && !known:
			return fmt.Errorf("%s is neither in zca-js nor in the list", name)
		case !exists:
			delete(l.Files, name)
			continue
		case !known:
			e.State = todo
		case e.State != todo:
			e.Blob = blob
		}
		l.Files[name] = e
	}
	if len(l.compare(theirs, commit)) == 0 {
		l.Commit = commit
	}
	return nil
}

// checkout reads the commit of a zca-js checkout and the hashes of its files under src/.
func checkout(dir string) (commit string, files map[string]string, err error) {
	git := func(args ...string) string {
		out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
		if e != nil && err == nil {
			err = fmt.Errorf("git %s: %w", args[0], e)
		}
		return string(out)
	}
	commit = strings.TrimSpace(git("rev-parse", "HEAD"))
	files = map[string]string{}
	for line := range strings.Lines(git("ls-tree", "-r", "HEAD", "src")) {
		info, name, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if fields := strings.Fields(info); len(fields) == 3 {
			files[name] = fields[2]
		}
	}
	if err == nil && len(files) == 0 {
		err = fmt.Errorf("%s has no files in src/", dir)
	}
	return commit, files, err
}

// differing lists the recordings that are not the same in two folders.
func differing(ours, theirs fs.FS) ([]string, error) {
	names := map[string]bool{}
	for _, folder := range []fs.FS{ours, theirs} {
		err := fs.WalkDir(folder, ".", func(name string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && path.Ext(name) == ".json" {
				names[name] = true
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	var different []string
	for _, name := range slices.Sorted(maps.Keys(names)) {
		a, errA := fs.ReadFile(ours, name)
		b, errB := fs.ReadFile(theirs, name)
		if errA != nil || errB != nil || !bytes.Equal(a, b) {
			different = append(different, "Recording differs: `upstream/golden/"+name+"`")
		}
	}
	return different, nil
}

func (l list) progress() string {
	count := map[string]int{}
	for _, e := range l.Files {
		count[e.State]++
	}
	return fmt.Sprintf("zca-js files: %d ported, %d partly, %d to do, %d skipped.", count[ported], count[partly], count[todo], count[skipped])
}

func run() (clean bool, err error) {
	repo := flag.String("repo", ".", "the root of this repo")
	src := flag.String("src", "", "a zca-js checkout to compare with")
	recorded := flag.String("recorded", "", "a folder with recordings made from that checkout")
	accept := flag.Bool("accept", false, "note the new version of the zca-js files given as arguments")
	flag.Parse()

	listFile := filepath.Join(*repo, "upstream", "files.json")
	data, err := os.ReadFile(listFile)
	if err != nil {
		return false, err
	}
	var l list
	if err := json.Unmarshal(data, &l); err != nil {
		return false, fmt.Errorf("%s: %w", listFile, err)
	}
	var commit string
	var theirs map[string]string
	if *src != "" {
		if commit, theirs, err = checkout(*src); err != nil {
			return false, err
		}
	}
	if *accept {
		if *src == "" || flag.NArg() == 0 {
			return false, fmt.Errorf("-accept needs -src and the names of zca-js files")
		}
		if err := l.accept(flag.Args(), theirs, commit); err != nil {
			return false, err
		}
		data, err := json.MarshalIndent(l, "", "  ")
		if err != nil {
			return false, err
		}
		if err := os.WriteFile(listFile, append(data, '\n'), 0o644); err != nil {
			return false, err
		}
	}

	findings := l.verify(os.DirFS(*repo))
	if *src != "" {
		fmt.Printf("Compared with zca-js [`%.10s`](%s/commit/%s). We match [`%.10s`](%s/commit/%s) ([all changes](%s/compare/%s...%s)).\n\n",
			commit, zcaJS, commit, l.Commit, zcaJS, l.Commit, zcaJS, l.Commit, commit)
		findings = append(findings, l.compare(theirs, commit)...)
	}
	if *recorded != "" {
		different, err := differing(os.DirFS(filepath.Join(*repo, "upstream", "golden")), os.DirFS(*recorded))
		if err != nil {
			return false, err
		}
		findings = append(findings, different...)
	}
	for _, finding := range findings {
		fmt.Println("- " + finding)
	}
	if len(findings) == 0 {
		fmt.Println("No differences.")
	}
	fmt.Println("\n" + l.progress())
	return len(findings) == 0, nil
}

func main() {
	clean, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}
	if !clean {
		os.Exit(1)
	}
}
