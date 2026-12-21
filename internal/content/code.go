package content

import (
	"regexp"
	"strings"
	"unicode"
)

// Keywords that introduce a verification code. Detection is deliberately conservative:
// a number counts only when one of these appears in the subject or shortly before it.
// English phrases match whole words, so "pin" never matches "shipping"; a bare "code"
// is excluded because promo and postal codes are common.
var englishKeyword = regexp.MustCompile(`(?i)\b(?:verification|security|login|sign[- ]?in|confirmation|access|authentication|auth|one[- ]time|your) (?:code|pin|passcode)\b|\bcode (?:is|:)|\bcode:|\b(?:passcode|otp|2fa|pin)\b`)

var localizedKeywords = phrasePattern([]string{
	"验证码", "校验码", "动态码", "动态密码", "确认码", "安全码", "登录码", "安全代码", "验证代码",
	"驗證碼", "認證碼", "校驗碼", "動態碼", "動態密碼", "確認碼", "安全碼", "登入碼", "安全性代碼", "驗證代碼",
	"認証コード", "確認コード", "ワンタイム", "セキュリティコード", "ログインコード", "認証番号",
	"인증번호", "인증 번호", "인증 코드", "인증코드", "보안 코드", "로그인 코드", "확인 코드",
	"Bestätigungscode", "Verifizierungscode", "Sicherheitscode", "Anmeldecode", "Einmalcode", "Einmalpasswort", "Zugangscode",
	"code de vérification", "code de confirmation", "code de sécurité", "code de connexion", "code d'accès", "code d’accès",
	"code à usage unique", "mot de passe à usage unique",
	"código de verificación", "código de confirmación", "código de seguridad", "código de acceso", "código de inicio de sesión",
	"código de un solo uso", "contraseña de un solo uso",
	"código de verificação", "código de confirmação", "código de segurança", "código de login", "código de uso único", "senha de uso único",
})

// defaultShape matches 4–8 digits, optionally split once by a space or hyphen ("915 406"),
// or a 6–8 character uppercase code ("G7K2QX", "MR5SNQ", "QWXTRP").
var defaultShape = codeShape{candidate: regexp.MustCompile(`\b(\d{3,4}[ -]\d{3,4}|\d{4,8}|[A-Z0-9]{6,8})\b`), valid: plausible}

// keywordWindow is how far before a candidate, in bytes, a keyword may appear.
const keywordWindow = 120

// codeShape finds candidate text and rejects forms that are rarely codes.
type codeShape struct {
	candidate *regexp.Regexp
	valid     func(code string) bool
}

// codeHit is one candidate with its position, so context is inspected only when needed.
type codeHit struct {
	code, source string
	start, end   int
}

// findCode returns the first accepted candidate. Amounts, dates, times and identifiers
// are rejected for every shape.
func findCode(s string, shape codeShape, accept func(codeHit) bool) string {
	for _, loc := range shape.candidate.FindAllStringIndex(s, -1) {
		code := strings.NewReplacer(" ", "", "-", "").Replace(s[loc[0]:loc[1]])
		if !shape.valid(code) || embedded(s, loc[0], loc[1]) {
			continue
		}
		if accept(codeHit{code: code, source: s, start: loc[0], end: loc[1]}) {
			return code
		}
	}
	return ""
}

// confidentHit accepts an all-letter code only when the email sets it on its own line;
// inside a sentence the same shape is an ordinary capitalised word.
func confidentHit(h codeHit) bool { return containsDigit(h.code) || h.ownLine() }

func (h codeHit) before(window int) string { return h.source[max(0, h.start-window):h.start] }

// ownLine reports whether only whitespace shares the candidate's line.
func (h codeHit) ownLine() bool {
	lineStart := strings.LastIndexByte(h.source[:h.start], '\n') + 1
	lineEnd := len(h.source)
	if i := strings.IndexByte(h.source[h.end:], '\n'); i >= 0 {
		lineEnd = h.end + i
	}
	return strings.TrimSpace(h.source[lineStart:h.start]) == "" && strings.TrimSpace(h.source[h.end:lineEnd]) == ""
}

// plausible rejects lengths and shapes that are rarely codes.
func plausible(code string) bool {
	if len(code) < 4 || len(code) > 8 {
		return false
	}
	digits := 0
	for _, r := range code {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	if digits == len(code) {
		return !yearLike(code)
	}
	// Letter codes are 6–8 characters with at least two letters; a code with no digits is
	// accepted only on its own line (see confidentHit).
	return len(code) >= 6 && len(code)-digits >= 2
}

// yearLike reports a bare four-digit year, far more common than such a code near "code".
func yearLike(code string) bool {
	return len(code) == 4 && !strings.ContainsFunc(code, func(r rune) bool { return !unicode.IsDigit(r) }) &&
		(strings.HasPrefix(code, "19") || strings.HasPrefix(code, "20"))
}

func containsDigit(s string) bool {
	return strings.IndexFunc(s, unicode.IsDigit) >= 0
}

// embedded rejects numbers that are part of amounts, dates, times, versions, phone
// numbers or identifiers such as "#12345678" and "ORD-123456".
// Sentence punctuation after a code ("is 482913.") is allowed; the same characters
// between digits ("3,284.50", "2026.10.15", "10:32") are not.
func embedded(s string, start, end int) bool {
	before, beforeNext := lastRunes(s[:start])
	after, afterNext := firstRunes(s[end:])
	switch before {
	case '#', '-', '_', '@', '/', '$', '¥', '€', '£', '￥', '+', '=':
		return true
	case '.', ',', ':':
		if unicode.IsDigit(beforeNext) {
			return true
		}
	}
	switch after {
	case '#', '-', '_', '@', '/', '%', '元', '円':
		return true
	case '.', ',', ':':
		if unicode.IsDigit(afterNext) {
			return true
		}
	}
	return false
}

// firstRunes returns the first two runes of s.
func firstRunes(s string) (rune, rune) {
	var r [2]rune
	i := 0
	for _, c := range s {
		if i == 2 {
			break
		}
		r[i] = c
		i++
	}
	return r[0], r[1]
}

// lastRunes returns the last rune of s and the rune before it.
func lastRunes(s string) (rune, rune) {
	r := []rune(s)
	switch len(r) {
	case 0:
		return 0, 0
	case 1:
		return r[0], 0
	}
	return r[len(r)-1], r[len(r)-2]
}
