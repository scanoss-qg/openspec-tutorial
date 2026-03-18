// Code generated during OpenSpec apply: basic-cli
// Spec: openspec/changes/basic-cli/specs/scanner.md
package rules

import "regexp"

// Rule defines a detection pattern for a cryptographic algorithm.
type Rule struct {
	Algorithm string
	Category  string // "hashing" | "symmetric" | "asymmetric"
	Severity  string // "vulnerable" | "deprecated" | "secure"
	// Patterns maps language name to a list of regexps.
	// Use key "any" for language-agnostic patterns.
	Patterns map[string][]*regexp.Regexp
}

// All returns the complete list of detection rules.
func All() []Rule {
	return all
}

var all = []Rule{
	{
		Algorithm: "MD5",
		Category:  "hashing",
		Severity:  "vulnerable",
		Patterns: map[string][]*regexp.Regexp{
			"python": {
				regexp.MustCompile(`hashlib\.md5\s*\(`),
				regexp.MustCompile(`\bMD5\s*\(`),
			},
			"go": {
				regexp.MustCompile(`md5\.New\(\)`),
				regexp.MustCompile(`md5\.Sum\(`),
			},
			"js": {
				regexp.MustCompile(`createHash\(\s*['"]md5['"]\s*\)`),
			},
		},
	},
	{
		Algorithm: "SHA-1",
		Category:  "hashing",
		Severity:  "deprecated",
		Patterns: map[string][]*regexp.Regexp{
			"python": {
				regexp.MustCompile(`hashlib\.sha1\s*\(`),
				regexp.MustCompile(`\bSHA1\s*\(`),
			},
			"go": {
				regexp.MustCompile(`sha1\.New\(\)`),
				regexp.MustCompile(`sha1\.Sum\(`),
			},
			"js": {
				regexp.MustCompile(`createHash\(\s*['"]sha1['"]\s*\)`),
			},
		},
	},
	{
		Algorithm: "SHA-256",
		Category:  "hashing",
		Severity:  "secure",
		Patterns: map[string][]*regexp.Regexp{
			"python": {
				regexp.MustCompile(`hashlib\.sha256\s*\(`),
				regexp.MustCompile(`\bSHA256\s*\(`),
			},
			"go": {
				regexp.MustCompile(`sha256\.New\(\)`),
				regexp.MustCompile(`sha256\.Sum256\(`),
			},
			"js": {
				regexp.MustCompile(`createHash\(\s*['"]sha256['"]\s*\)`),
			},
		},
	},
	{
		Algorithm: "SHA-512",
		Category:  "hashing",
		Severity:  "secure",
		Patterns: map[string][]*regexp.Regexp{
			"python": {
				regexp.MustCompile(`hashlib\.sha512\s*\(`),
			},
			"go": {
				regexp.MustCompile(`sha512\.New\(\)`),
				regexp.MustCompile(`sha512\.Sum512\(`),
			},
			"js": {
				regexp.MustCompile(`createHash\(\s*['"]sha512['"]\s*\)`),
			},
		},
	},
	{
		Algorithm: "AES-128",
		Category:  "symmetric",
		Severity:  "deprecated",
		Patterns: map[string][]*regexp.Regexp{
			"python": {
				regexp.MustCompile(`AES\.new\(`),
			},
			"go": {
				regexp.MustCompile(`aes\.NewCipher\(`),
			},
		},
	},
	{
		Algorithm: "DES",
		Category:  "symmetric",
		Severity:  "vulnerable",
		Patterns: map[string][]*regexp.Regexp{
			"python": {
				regexp.MustCompile(`\bDES\.new\s*\(`),
				regexp.MustCompile(`from\s+Crypto\.Cipher\s+import\s+DES\b`),
			},
			"go": {
				regexp.MustCompile(`des\.NewCipher\(`),
			},
		},
	},
	{
		Algorithm: "3DES",
		Category:  "symmetric",
		Severity:  "deprecated",
		Patterns: map[string][]*regexp.Regexp{
			"python": {
				regexp.MustCompile(`DES3\.new\s*\(`),
				regexp.MustCompile(`from\s+Crypto\.Cipher\s+import\s+DES3\b`),
			},
			"go": {
				regexp.MustCompile(`des\.NewTripleDESCipher\(`),
			},
		},
	},
	{
		Algorithm: "RSA",
		Category:  "asymmetric",
		Severity:  "secure",
		Patterns: map[string][]*regexp.Regexp{
			"python": {
				regexp.MustCompile(`RSA\.generate\s*\(`),
				regexp.MustCompile(`from\s+Crypto\.PublicKey\s+import\s+RSA\b`),
				regexp.MustCompile(`rsa\.generate_private_key\s*\(`),
			},
			"go": {
				regexp.MustCompile(`rsa\.GenerateKey\(`),
				regexp.MustCompile(`rsa\.EncryptPKCS1v15\(`),
				regexp.MustCompile(`rsa\.DecryptPKCS1v15\(`),
			},
			"js": {
				regexp.MustCompile(`generateKeyPair\(\s*['"]rsa['"]\s*,`),
			},
		},
	},
}
