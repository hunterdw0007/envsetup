package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const baselinePath = ".github/comment-baseline"

var (
	excluded = []string{"config.example.sh", "tests/fixtures/"}

	goDirective    = regexp.MustCompile(`^//(line |extern |export |[a-z0-9]+:[a-z0-9])`)
	shDirective    = regexp.MustCompile(`^\s*shellcheck\s`)
	dependabotPin  = regexp.MustCompile(`uses:\s+\S+@[0-9a-f]{40}\s+#\s+v\S+\s*$`)
	yamlDirective  = regexp.MustCompile(`^#\s*shellcheck\s`)
	errRatchetFail = errors.New("comment ratchet failed")
)

type comment struct {
	Line  int
	Start int
	End   int
	Text  string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: comments <check|update|list|strip> [file...]")
		os.Exit(2)
	}
	args := os.Args[2:]
	if os.Args[1] == "check" || os.Args[1] == "update" {
		args = nil
	}
	files, err := targets(args)
	if err == nil {
		err = run(os.Args[1], files)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cmd string, files []string) error {
	switch cmd {
	case "list":
		return list(files)
	case "strip":
		return stripFiles(files)
	case "check":
		return check(files)
	case "update":
		return update(files)
	}
	return fmt.Errorf("unknown command %q", cmd)
}

func targets(args []string) ([]string, error) {
	if len(args) > 0 {
		return args, nil
	}
	out, err := exec.Command("git", "ls-files", "*.go", "*.sh", "*.yml", "*.yaml").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for _, f := range strings.Fields(string(out)) {
		if !isExcluded(f) {
			files = append(files, f)
		}
	}
	return files, nil
}

func isExcluded(path string) bool {
	return slices.ContainsFunc(excluded, func(e string) bool {
		return path == e || strings.HasSuffix(e, "/") && strings.HasPrefix(path, e)
	})
}

func comments(path string, src []byte) ([]comment, error) {
	switch filepath.Ext(path) {
	case ".go":
		return goComments(path, src)
	case ".sh":
		return shComments(src)
	case ".yml", ".yaml":
		return yamlComments(src), nil
	}
	return nil, fmt.Errorf("%s: unsupported file type", path)
}

func goComments(path string, src []byte) ([]comment, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var cs []comment
	for _, g := range f.Comments {
		for _, c := range g.List {
			if goDirective.MatchString(c.Text) {
				continue
			}
			start := fset.Position(c.Pos())
			cs = append(cs, comment{start.Line, start.Offset, fset.Position(c.End()).Offset, c.Text})
		}
	}
	return cs, nil
}

func shComments(src []byte) ([]comment, error) {
	cmd := exec.Command("shfmt", "--to-json")
	cmd.Stdin = bytes.NewReader(src)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("shfmt --to-json: %w", err)
	}
	var tree any
	if err := json.Unmarshal(out, &tree); err != nil {
		return nil, err
	}
	var cs []comment
	var walk func(any)
	walk = func(n any) {
		switch n := n.(type) {
		case []any:
			for _, v := range n {
				walk(v)
			}
		case map[string]any:
			hash, isHash := n["Hash"].(map[string]any)
			text, isText := n["Text"].(string)
			if isHash && isText {
				line, offset := int(hash["Line"].(float64)), int(hash["Offset"].(float64))
				if !(line == 1 && strings.HasPrefix(text, "!")) && !shDirective.MatchString(text) {
					cs = append(cs, comment{line, offset, offset + 1 + len(text), "#" + text})
				}
				return
			}
			for _, v := range n {
				walk(v)
			}
		}
	}
	walk(tree)
	sort.Slice(cs, func(i, j int) bool { return cs[i].Start < cs[j].Start })
	return cs, nil
}

func yamlComments(src []byte) []comment {
	var cs []comment
	offset := 0
	for i, line := range strings.SplitAfter(string(src), "\n") {
		body := strings.TrimRight(line, "\n")
		if at := yamlHash(body); at >= 0 && !dependabotPin.MatchString(body) && !yamlDirective.MatchString(body[at:]) {
			cs = append(cs, comment{i + 1, offset + at, offset + len(body), body[at:]})
		}
		offset += len(line)
	}
	return cs
}

func yamlHash(line string) int {
	var quote rune
	for i, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'':
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' || line[i-1] == ':' {
				quote = r
			}
		case r == '#':
			before := i == 0 || line[i-1] == ' ' || line[i-1] == '\t'
			after := i+1 == len(line) || line[i+1] == ' ' || line[i+1] == '\t'
			if before && after {
				return i
			}
		}
	}
	return -1
}

func lines(cs []comment) int {
	n := 0
	for _, c := range cs {
		n += strings.Count(c.Text, "\n") + 1
	}
	return n
}

func list(files []string) error {
	return each(files, func(path string, src []byte, cs []comment) error {
		for _, c := range cs {
			for i, l := range strings.Split(c.Text, "\n") {
				fmt.Printf("%s:%d:%s\n", path, c.Line+i, l)
			}
		}
		return nil
	})
}

func each(files []string, fn func(string, []byte, []comment) error) error {
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		cs, err := comments(path, src)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if err := fn(path, src, cs); err != nil {
			return err
		}
	}
	return nil
}

func stripFiles(files []string) error {
	return each(files, func(path string, src []byte, cs []comment) error {
		if len(cs) == 0 {
			return nil
		}
		out := strip(src, cs)
		if filepath.Ext(path) == ".go" {
			formatted, err := format.Source(out)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			out = formatted
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		return os.WriteFile(path, out, info.Mode())
	})
}

func strip(src []byte, cs []comment) []byte {
	var out []byte
	prev := 0
	for _, c := range cs {
		lineStart := bytes.LastIndexByte(src[:c.Start], '\n') + 1
		lineEnd := len(src)
		if i := bytes.IndexByte(src[c.End:], '\n'); i >= 0 {
			lineEnd = c.End + i
		}
		before := bytes.TrimRight(src[lineStart:c.Start], " \t")
		after := bytes.TrimSpace(src[c.End:lineEnd])
		switch {
		case len(before) == 0 && len(after) == 0:
			out = append(out, src[prev:lineStart]...)
			prev = min(lineEnd+1, len(src))
		case len(after) == 0:
			out = append(out, src[prev:lineStart]...)
			out = append(out, before...)
			prev = lineEnd
		default:
			out = append(out, src[prev:c.Start]...)
			prev = c.End
		}
	}
	return append(out, src[prev:]...)
}

func counts(files []string) (map[string]int, error) {
	got := map[string]int{}
	err := each(files, func(path string, _ []byte, cs []comment) error {
		if n := lines(cs); n > 0 {
			got[path] = n
		}
		return nil
	})
	return got, err
}

func readBaseline() (map[string]int, error) {
	f, err := os.Open(baselinePath)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]int{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	base := map[string]int{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		count, path, ok := strings.Cut(sc.Text(), " ")
		n, err := strconv.Atoi(count)
		if !ok || err != nil {
			return nil, fmt.Errorf("%s: bad line %q", baselinePath, sc.Text())
		}
		base[path] = n
	}
	return base, sc.Err()
}

func writeBaseline(base map[string]int) error {
	paths := make([]string, 0, len(base))
	for p := range base {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var b strings.Builder
	for _, p := range paths {
		fmt.Fprintf(&b, "%d %s\n", base[p], p)
	}
	return os.WriteFile(baselinePath, []byte(b.String()), 0o644)
}

func compare(base, got map[string]int, scope []string) (grew, shrank []string) {
	for _, path := range scope {
		switch b, g := base[path], got[path]; {
		case g > b:
			grew = append(grew, fmt.Sprintf("%s: %d comment lines, the baseline allows %d", path, g, b))
		case g < b:
			shrank = append(shrank, fmt.Sprintf("%s: %d comment lines, the baseline still says %d", path, g, b))
		}
	}
	for path, b := range base {
		if !slices.Contains(scope, path) {
			shrank = append(shrank, fmt.Sprintf("%s: gone or excluded, the baseline still says %d", path, b))
		}
	}
	sort.Strings(grew)
	sort.Strings(shrank)
	return grew, shrank
}

func check(files []string) error {
	base, err := readBaseline()
	if err != nil {
		return err
	}
	got, err := counts(files)
	if err != nil {
		return err
	}
	grew, shrank := compare(base, got, files)
	for _, msg := range grew {
		fmt.Println("new comment:", msg)
	}
	for _, msg := range shrank {
		fmt.Println("lower the baseline:", msg)
	}
	if len(grew) > 0 {
		fmt.Println("envsetup bans new comments. Record the reason in an ADR (docs/adr/) instead.")
		fmt.Println("Run `go run ./.github/scripts/comments list <file>` to see them.")
	}
	if len(shrank) > 0 {
		fmt.Println("Run `go run ./.github/scripts/comments update` and commit .github/comment-baseline.")
	}
	if len(grew)+len(shrank) > 0 {
		return errRatchetFail
	}
	total := 0
	for _, n := range got {
		total += n
	}
	fmt.Printf("ok: %d comment lines left in %d files\n", total, len(got))
	return nil
}

func update(files []string) error {
	base, err := readBaseline()
	if err != nil {
		return err
	}
	got, err := counts(files)
	if err != nil {
		return err
	}
	_, statErr := os.Stat(baselinePath)
	if grew, _ := compare(base, got, files); len(grew) > 0 && statErr == nil {
		for _, msg := range grew {
			fmt.Println("new comment:", msg)
		}
		return errors.New("update only lowers the baseline: delete the new comments first")
	}
	return writeBaseline(got)
}
