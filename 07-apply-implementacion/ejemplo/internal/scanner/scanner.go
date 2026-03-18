// Code generated during OpenSpec apply: basic-cli
// Spec: openspec/changes/basic-cli/specs/scanner.md
// Design: openspec/changes/basic-cli/design.md
package scanner

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/myorg/cryptoscan/internal/rules"
)

// Finding represents a detected cryptographic algorithm usage.
type Finding struct {
	Algorithm string
	Line      int
	Snippet   string
	Severity  string
	Category  string
}

// ScanFile scans the file at path and returns all cryptographic findings.
// Returns an error if the file cannot be read or is not scannable.
func ScanFile(path string) ([]Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", path)
		}
		return nil, fmt.Errorf("cannot read file: %s", path)
	}
	defer f.Close()

	lang := detectLanguage(path)

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if !utf8.ValidString(line) {
			return nil, fmt.Errorf("file is not scannable (non-UTF8 content): %s", path)
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %s: %w", path, err)
	}

	content := strings.Join(lines, "\n")
	return ScanContent(content, lang), nil
}

// ScanContent scans raw source code with a known language hint.
// language should be one of: "python", "go", "js", or "" for all patterns.
// Useful for testing without creating temporary files.
func ScanContent(content, language string) []Finding {
	lines := strings.Split(content, "\n")
	// seen tracks (lineNum, algorithm) to avoid duplicate findings per line.
	seen := make(map[string]bool)
	var findings []Finding

	for _, rule := range rules.All() {
		patterns := rule.Patterns[language]
		if len(patterns) == 0 {
			// Fall back to all patterns if language not found or empty lang
			for _, pp := range rule.Patterns {
				patterns = append(patterns, pp...)
			}
		}

		for lineNum, line := range lines {
			key := fmt.Sprintf("%d:%s", lineNum+1, rule.Algorithm)
			if seen[key] {
				continue
			}
			for _, re := range patterns {
				if re.MatchString(line) {
					findings = append(findings, Finding{
						Algorithm: rule.Algorithm,
						Line:      lineNum + 1, // 1-based
						Snippet:   strings.TrimSpace(line),
						Severity:  rule.Severity,
						Category:  rule.Category,
					})
					seen[key] = true
					break
				}
			}
		}
	}

	return findings
}

// detectLanguage returns the language identifier based on file extension.
func detectLanguage(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".py", ".pyw":
		return "python"
	case ".go":
		return "go"
	case ".js", ".mjs", ".cjs", ".ts", ".tsx":
		return "js"
	default:
		return ""
	}
}
