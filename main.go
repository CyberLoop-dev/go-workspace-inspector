package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Module struct {
	Path string `json:"path"`
	Exists bool `json:"exists"`
	HasGoMod bool `json:"has_go_mod"`
}
type Replacement struct {
	Old string `json:"old"`
	New string `json:"new"`
	Local bool `json:"local"`
	Exists *bool `json:"exists,omitempty"`
}
type Report struct {
	File string `json:"file"`
	GoVersion string `json:"go_version,omitempty"`
	Toolchain string `json:"toolchain,omitempty"`
	Modules []Module `json:"modules"`
	Replacements []Replacement `json:"replacements"`
	Warnings []string `json:"warnings"`
}

func cleanLine(line string) string {
	if i := strings.Index(line, "//"); i >= 0 { line = line[:i] }
	return strings.TrimSpace(line)
}
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if v, err := strconv.Unquote(s); err == nil { return v }
	return strings.Trim(s, "\"" )
}
func parse(file string) (Report, error) {
	data, err := os.Open(file)
	if err != nil { return Report{}, err }
	defer data.Close()
	abs, err := filepath.Abs(file)
	if err != nil { return Report{}, err }
	report := Report{File: abs, Modules: []Module{}, Replacements: []Replacement{}, Warnings: []string{}}
	base := filepath.Dir(abs)
	scanner := bufio.NewScanner(data)
	block := ""
	lineNo := 0
	seen := map[string]bool{}
	for scanner.Scan() {
		lineNo++
		line := cleanLine(scanner.Text())
		if line == "" { continue }
		if line == ")" { block = ""; continue }
		if strings.HasSuffix(line, "(") {
			block = strings.TrimSpace(strings.TrimSuffix(line, "("))
			continue
		}
		fields := strings.Fields(line)
		directive := block
		value := line
		if block == "" {
			directive = fields[0]
			value = strings.TrimSpace(strings.TrimPrefix(line, directive))
		}
		switch directive {
		case "go":
			if report.GoVersion == "" { report.GoVersion = strings.TrimSpace(value) }
		case "toolchain":
			report.Toolchain = strings.TrimSpace(value)
		case "use":
			path := unquote(value)
			if path == "" { report.Warnings = append(report.Warnings, fmt.Sprintf("line %d: empty use path", lineNo)); continue }
			if seen[path] { report.Warnings = append(report.Warnings, fmt.Sprintf("line %d: duplicate use path %q", lineNo, path)); continue }
			seen[path] = true
			full := filepath.Clean(filepath.Join(base, path))
			info, statErr := os.Stat(full)
			hasMod := false
			if statErr == nil && info.IsDir() { _, modErr := os.Stat(filepath.Join(full, "go.mod")); hasMod = modErr == nil }
			report.Modules = append(report.Modules, Module{Path: path, Exists: statErr == nil && info.IsDir(), HasGoMod: hasMod})
		case "replace":
			parts := strings.SplitN(value, "=>", 2)
			if len(parts) != 2 { report.Warnings = append(report.Warnings, fmt.Sprintf("line %d: malformed replace directive", lineNo)); continue }
			old, next := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
			tokens := strings.Fields(old)
			if len(tokens) > 1 { old = strings.Join(tokens, " ") }
			nextTokens := strings.Fields(next)
			if len(nextTokens) > 0 { next = nextTokens[0] }
			next = unquote(next)
			repl := Replacement{Old: old, New: next, Local: strings.HasPrefix(next, "./") || strings.HasPrefix(next, "../")}
			if repl.Local { exists := false; info, e := os.Stat(filepath.Join(base, next)); exists = e == nil && info.IsDir(); repl.Exists = &exists }
			report.Replacements = append(report.Replacements, repl)
		}
	}
	if err := scanner.Err(); err != nil { return Report{}, err }
	return report, nil
}
func main() {
	jsonOut := flag.Bool("json", false, "print JSON")
	flag.Parse()
	file := "go.work"
	if flag.NArg() > 0 { file = flag.Arg(0) }
	report, err := parse(file)
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
	if *jsonOut { enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  "); _ = enc.Encode(report); return }
	fmt.Printf("Workspace: %s\nGo: %s  Toolchain: %s\n", report.File, report.GoVersion, report.Toolchain)
	for _, m := range report.Modules { status := "OK"; if !m.Exists || !m.HasGoMod { status = "CHECK" }; fmt.Printf("%-7s use %s (go.mod: %t)\n", status, m.Path, m.HasGoMod) }
	for _, r := range report.Replacements { fmt.Printf("replace %s => %s", r.Old, r.New); if r.Local && r.Exists != nil && !*r.Exists { fmt.Print(" [MISSING LOCAL PATH]") }; fmt.Println() }
	for _, w := range report.Warnings { fmt.Println("warning:", w) }
}
