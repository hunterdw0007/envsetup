package main

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

func texts(cs []comment) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Text)
	}
	return out
}

func TestGoComments(t *testing.T) {
	src := "package p\n\n//go:embed x\nvar a = \"// not\" // trailing\n\n// doc\n/* block\nlines */\nfunc f() {}\n"
	cs, err := goComments("p.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"// trailing", "// doc", "/* block\nlines */"}
	if got := texts(cs); !reflect.DeepEqual(got, want) {
		t.Errorf("comments = %q, want %q", got, want)
	}
	if got := lines(cs); got != 4 {
		t.Errorf("lines = %d, want 4", got)
	}
	out := string(strip([]byte(src), cs))
	if want := "package p\n\n//go:embed x\nvar a = \"// not\"\n\nfunc f() {}\n"; out != want {
		t.Errorf("strip = %q, want %q", out, want)
	}
}

func TestShComments(t *testing.T) {
	if _, err := exec.LookPath("shfmt"); err != nil {
		t.Skip("shfmt is not on PATH")
	}
	src := "#!/usr/bin/env bash\n# shellcheck disable=SC2016 # why\n# whole\necho \"a # b\" ${#x} # trailing\ncat <<EOF\n# data\nEOF\n"
	cs, err := shComments([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := texts(cs), []string{"# whole", "# trailing"}; !reflect.DeepEqual(got, want) {
		t.Errorf("comments = %q, want %q", got, want)
	}
	out := string(strip([]byte(src), cs))
	if want := "#!/usr/bin/env bash\n# shellcheck disable=SC2016 # why\necho \"a # b\" ${#x}\ncat <<EOF\n# data\nEOF\n"; out != want {
		t.Errorf("strip = %q, want %q", out, want)
	}
}

func TestYAMLComments(t *testing.T) {
	src := strings.Join([]string{
		"# head",
		"on: push # trailing",
		"      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1",
		"        run: echo \"a # b\" 'c # d'",
		"          ## Markdown heading",
		"          # shellcheck disable=SC2086",
		"          echo $#",
		"",
	}, "\n")
	cs := yamlComments([]byte(src))
	if got, want := texts(cs), []string{"# head", "# trailing"}; !reflect.DeepEqual(got, want) {
		t.Errorf("comments = %q, want %q", got, want)
	}
	if cs[1].Line != 2 {
		t.Errorf("line = %d, want 2", cs[1].Line)
	}
}

func TestCompare(t *testing.T) {
	base := map[string]int{"a.go": 3, "b.sh": 2, "gone.sh": 1}
	got := map[string]int{"a.go": 4, "b.sh": 1, "new.yml": 1}
	grew, shrank := compare(base, got, []string{"a.go", "b.sh", "new.yml", "clean.go"})
	if len(grew) != 2 || !strings.HasPrefix(grew[0], "a.go:") || !strings.HasPrefix(grew[1], "new.yml:") {
		t.Errorf("grew = %q", grew)
	}
	if len(shrank) != 2 || !strings.HasPrefix(shrank[0], "b.sh:") || !strings.HasPrefix(shrank[1], "gone.sh:") {
		t.Errorf("shrank = %q", shrank)
	}
	if grew, shrank := compare(got, got, []string{"a.go", "b.sh", "new.yml"}); len(grew)+len(shrank) != 0 {
		t.Errorf("same counts: grew = %q, shrank = %q", grew, shrank)
	}
}

func TestExcluded(t *testing.T) {
	for path, want := range map[string]bool{
		"config.example.sh":      true,
		"tests/fixtures/x.sh":    true,
		"tests/smoke.sh":         false,
		"sub/config.example.sh":  false,
		"tests/fixturesx/a.yaml": false,
	} {
		if got := isExcluded(path); got != want {
			t.Errorf("isExcluded(%q) = %v, want %v", path, got, want)
		}
	}
}
