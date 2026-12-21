package content

import (
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	SenderDetect = "detect"
	SenderIgnore = "ignore"

	FormatDigits       = "digits"
	FormatAlphanumeric = "alphanumeric"

	MinCodeLength = 4
	MaxCodeLength = 12
)

// CodeRules are the owner's additions to the built-in detection. Built-in keywords and
// exclusions stay in this package, so upgrades improve them for every installation.
type CodeRules struct {
	Keywords []string     `json:"keywords"`
	Senders  []SenderRule `json:"senders"`
}

// SenderRule applies to one address, or to a domain and its subdomains.
type SenderRule struct {
	Sender string `json:"sender"`
	Action string `json:"action"`
	Format string `json:"format,omitempty"`
	Length int    `json:"length,omitempty"`
}

// CodeReason explains a detection result to the rule editor.
type CodeReason string

const (
	ReasonNone          CodeReason = "none"
	ReasonKeyword       CodeReason = "keyword"
	ReasonSenderRule    CodeReason = "sender_rule"
	ReasonSenderIgnored CodeReason = "sender_ignored"
)

type CodeMatch struct {
	Code   string     `json:"code"`
	Reason CodeReason `json:"reason"`
}

// CodeDetector is an immutable compilation of validated rules. A nil detector applies
// the built-in detection only.
type CodeDetector struct {
	keywords *regexp.Regexp
	senders  []compiledSender
}

type compiledSender struct {
	sender string
	ignore bool
	shape  codeShape
}

func NewCodeDetector(rules CodeRules) *CodeDetector {
	d := &CodeDetector{}
	if len(rules.Keywords) > 0 {
		d.keywords = phrasePattern(rules.Keywords)
	}
	for _, rule := range rules.Senders {
		compiled := compiledSender{sender: rule.Sender, ignore: rule.Action == SenderIgnore}
		if !compiled.ignore {
			compiled.shape = exactShape(rule.Format, rule.Length)
		}
		d.senders = append(d.senders, compiled)
	}
	return d
}

// Detect applies the most specific sender rule, then the built-in shapes near a built-in
// or added keyword. A sender rule that finds nothing never hides a built-in match.
func (d *CodeDetector) Detect(sender, subject, text string) CodeMatch {
	rule := d.senderRule(sender)
	if rule != nil && rule.ignore {
		return CodeMatch{Reason: ReasonSenderIgnored}
	}
	if rule != nil {
		if code := d.findExact(rule.shape, subject, text); code != "" {
			return CodeMatch{Code: code, Reason: ReasonSenderRule}
		}
	}
	if code := d.findNearKeyword(defaultShape, subject, text, confidentHit); code != "" {
		return CodeMatch{Code: code, Reason: ReasonKeyword}
	}
	return CodeMatch{Reason: ReasonNone}
}

// Extract parses a message and derives its readable text, excerpt and verification code.
// Sender and subject take part in code detection because many providers put the code there.
func (d *CodeDetector) Extract(raw io.Reader, sender, subject string) (Result, error) {
	text, err := readableText(io.LimitReader(raw, MaxMessageBytes))
	if err != nil {
		return Result{}, err
	}
	truncated := len(text) > MaxTextBytes
	text = clip(text, MaxTextBytes)
	code := d.Detect(sender, subject, text).Code
	return Result{Truncated: truncated, Text: text, Excerpt: excerpt(text, ExcerptBytes), Code: code,
		CodeLifetime: codeLifetime(subject, text, code)}, nil
}

// findExact trusts the owner's shape further than the defaults: a code on its own line
// needs no keyword, and an all-letter code may sit inside a sentence after one.
func (d *CodeDetector) findExact(shape codeShape, subject, text string) string {
	if code := d.findNearKeyword(shape, subject, text, confidentHit); code != "" {
		return code
	}
	if code := findCode(text, shape, func(h codeHit) bool { return h.ownLine() }); code != "" {
		return code
	}
	return d.findNearKeyword(shape, subject, text, func(codeHit) bool { return true })
}

func (d *CodeDetector) findNearKeyword(shape codeShape, subject, text string, accept func(codeHit) bool) string {
	inSubject := d.hasKeyword(subject)
	for _, source := range []string{subject, text} {
		anywhere := inSubject && len(source) <= keywordWindow*2
		if code := findCode(source, shape, func(h codeHit) bool {
			return accept(h) && (d.hasKeyword(h.before(keywordWindow)) || anywhere)
		}); code != "" {
			return code
		}
	}
	return ""
}

func (d *CodeDetector) hasKeyword(s string) bool {
	return englishKeyword.MatchString(s) || localizedKeywords.MatchString(s) ||
		(d != nil && d.keywords != nil && d.keywords.MatchString(s))
}

func (d *CodeDetector) senderRule(sender string) *compiledSender {
	if d == nil {
		return nil
	}
	sender = strings.ToLower(strings.TrimSpace(sender))
	_, domain, _ := strings.Cut(sender, "@")
	var best *compiledSender
	for i := range d.senders {
		rule := &d.senders[i]
		if rule.sender == sender {
			return rule
		}
		if domain != "" && (domain == rule.sender || strings.HasSuffix(domain, "."+rule.sender)) &&
			(best == nil || len(rule.sender) > len(best.sender)) {
			best = rule
		}
	}
	return best
}

// phrasePattern matches any phrase without regard to case or line wrapping. Phrases that
// start or end with a Latin letter or digit match whole words there.
func phrasePattern(phrases []string) *regexp.Regexp {
	patterns := make([]string, 0, len(phrases))
	for _, phrase := range phrases {
		words := strings.Fields(phrase)
		for i, word := range words {
			words[i] = regexp.QuoteMeta(word)
		}
		pattern := strings.Join(words, `\s+`)
		if first, _ := utf8.DecodeRuneInString(phrase); asciiWord(first) {
			pattern = `\b` + pattern
		}
		if last, _ := utf8.DecodeLastRuneInString(phrase); asciiWord(last) {
			pattern += `\b`
		}
		patterns = append(patterns, pattern)
	}
	return regexp.MustCompile(`(?i)(?:` + strings.Join(patterns, "|") + `)`)
}

func asciiWord(r rune) bool {
	return r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

// exactShape accepts one length, optionally split in half as codes are often printed.
func exactShape(format string, length int) codeShape {
	class, separator := `\d`, `[ -]`
	if format == FormatAlphanumeric {
		class, separator = `[A-Za-z0-9]`, `-`
	}
	pattern := class + `{` + strconv.Itoa(length) + `}`
	if length >= 6 {
		half := length / 2
		pattern += `|` + class + `{` + strconv.Itoa(half) + `}` + separator + class + `{` + strconv.Itoa(length-half) + `}`
	}
	return codeShape{candidate: regexp.MustCompile(`\b(?:` + pattern + `)\b`), valid: func(code string) bool {
		if containsDigit(code) {
			return !yearLike(code)
		}
		// Ordinary words share the all-letter shape, so only capitals count.
		return code == strings.ToUpper(code)
	}}
}
