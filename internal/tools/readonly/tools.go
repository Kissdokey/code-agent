package readonly

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"codeagent.local/agent/internal/toolutil"
)

type listDirArgs struct {
	Path      string `json:"path"`
	Recursive bool   `json:"recursive"`
}

type listEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
}

// ListDir lists directory entries under path.
func ListDir(workspace, argsJSON string) (string, error) {
	var args listDirArgs
	if err := toolutil.ParseArgs(argsJSON, &args); err != nil {
		return "", err
	}
	wsAbs, err := filepath.Abs(workspace)
	if err != nil {
		return "", err
	}
	root, err := toolutil.Resolve(workspace, args.Path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("not a directory: %s", args.Path)
	}

	var entries []listEntry
	if args.Recursive {
		err = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(wsAbs, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if rel == "." {
				return nil
			}
			entries = append(entries, listEntry{Name: d.Name(), Path: rel, Dir: d.IsDir()})
			return nil
		})
	} else {
		dirEntries, err := os.ReadDir(root)
		if err != nil {
			return "", err
		}
		for _, d := range dirEntries {
			rel := filepath.ToSlash(filepath.Join(argsPath(args.Path), d.Name()))
			entries = append(entries, listEntry{Name: d.Name(), Path: rel, Dir: d.IsDir()})
		}
	}
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(entries)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func argsPath(p string) string {
	if strings.TrimSpace(p) == "" {
		return "."
	}
	return strings.TrimSpace(p)
}

type readFileArgs struct {
	Path   string `json:"path"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

// ReadFile reads file content with optional line offset/limit.
func ReadFile(workspace, argsJSON string) (string, error) {
	var args readFileArgs
	if err := toolutil.ParseArgs(argsJSON, &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", fmt.Errorf("path is required")
	}
	abs, err := toolutil.Resolve(workspace, args.Path)
	if err != nil {
		return "", err
	}
	f, err := os.Open(abs)
	if err != nil {
		return "", err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if info.Size() > toolutil.MaxReadBytes {
		return readLimited(f, args.Offset, args.Limit, true)
	}
	return readLimited(f, args.Offset, args.Limit, false)
}

func readLimited(r io.Reader, offset, limit int, sizeTrunc bool) (string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	lineNo := 0
	var out strings.Builder
	linesRead := 0
	truncated := sizeTrunc

	for scanner.Scan() {
		lineNo++
		if offset > 0 && lineNo < offset {
			continue
		}
		if limit > 0 && linesRead >= limit {
			break
		}
		if linesRead >= toolutil.MaxReadLines {
			truncated = true
			break
		}
		if out.Len()+len(scanner.Text())+1 > toolutil.MaxReadBytes {
			truncated = true
			break
		}
		if linesRead > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(scanner.Text())
		linesRead++
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	s := out.String()
	if truncated {
		s += "\n[truncated]"
	}
	return s, nil
}

type globArgs struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path"`
}

// Glob finds paths matching pattern under path.
func Glob(workspace, argsJSON string) (string, error) {
	var args globArgs
	if err := toolutil.ParseArgs(argsJSON, &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Pattern) == "" {
		return "", fmt.Errorf("pattern is required")
	}
	base, err := toolutil.Resolve(workspace, args.Path)
	if err != nil {
		return "", err
	}
	matches, err := filepath.Glob(filepath.Join(base, args.Pattern))
	if err != nil {
		return "", err
	}
	ws, _ := filepath.Abs(workspace)
	var rel []string
	for _, m := range matches {
		if len(rel) >= toolutil.MaxGlobResults {
			break
		}
		r, err := filepath.Rel(ws, m)
		if err != nil {
			continue
		}
		rel = append(rel, filepath.ToSlash(r))
	}
	truncated := len(matches) > len(rel)
	b, err := json.Marshal(map[string]any{"matches": rel, "truncated": truncated})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

type grepArgs struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path"`
	Glob    string `json:"glob"`
}

// Grep searches files with a regular expression.
func Grep(workspace, argsJSON string) (string, error) {
	var args grepArgs
	if err := toolutil.ParseArgs(argsJSON, &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Pattern) == "" {
		return "", fmt.Errorf("pattern is required")
	}
	re, err := regexp.Compile(args.Pattern)
	if err != nil {
		return "", fmt.Errorf("invalid regex: %w", err)
	}
	target, err := toolutil.Resolve(workspace, args.Path)
	if err != nil {
		return "", err
	}

	var lines []string
	var size int
	appendLine := func(s string) {
		if size+len(s)+1 > toolutil.MaxGrepOutput {
			return
		}
		if len(lines) > 0 {
			size++
		}
		size += len(s)
		lines = append(lines, s)
	}

	info, err := os.Stat(target)
	if err != nil {
		return "", err
	}

	if !info.IsDir() {
		grepFile(target, workspace, re, appendLine)
	} else {
		filepath.WalkDir(target, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if args.Glob != "" {
				ok, _ := filepath.Match(args.Glob, d.Name())
				if !ok {
					return nil
				}
			}
			grepFile(p, workspace, re, appendLine)
			return nil
		})
	}

	out := strings.Join(lines, "\n")
	if len(out) >= toolutil.MaxGrepOutput {
		out = toolutil.TruncateBytes(out, toolutil.MaxGrepOutput)
	}
	if out == "" {
		return "[]", nil
	}
	return out, nil
}

func grepFile(path, workspace string, re *regexp.Regexp, appendLine func(string)) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	rel, err := filepath.Rel(workspace, path)
	if err != nil {
		rel = path
	}
	rel = filepath.ToSlash(rel)
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		if re.MatchString(sc.Text()) {
			appendLine(fmt.Sprintf("%s:%d:%s", rel, lineNo, sc.Text()))
		}
	}
}
