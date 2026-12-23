package cooklang

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type stateFn func(*lexer) stateFn

type itemType int

const (
	itemEOF itemType = iota
	itemText
	itemComment
	itemMetadata
	itemFrontMatter
	itemStep
	itemSection
	itemNote
	itemLineBreak
	itemIngredient
	itemCookware
	itemTimer
)

type item struct {
	typ itemType
	val string
}

type lexer struct {
	input     string
	spec      Spec
	start     int
	lineStart int
	pos       int
	width     int
	state     stateFn
	items     []item
}

func newLexer(input string, spec Spec) *lexer {
	return &lexer{
		input: strings.ReplaceAll(input, "\r\n", "\n"),
		spec:  spec,
		state: lexStart,
	}
}

func (l *lexer) nextItem() item {
	for len(l.items) == 0 {
		if l.state == nil {
			return item{typ: itemEOF}
		}
		l.state = l.state(l)
	}
	it := l.items[0]
	l.items = l.items[1:]
	if len(l.items) == 0 {
		l.items = l.items[:0]
	}
	return it
}

func (l *lexer) next() (r rune) {
	if l.pos >= len(l.input) {
		l.width = 0
		return eof
	}
	r, l.width = utf8.DecodeRuneInString(l.input[l.pos:])
	l.pos += l.width
	return r
}

func (l *lexer) backup() {
	l.pos -= l.width
}

func (l *lexer) peek() rune {
	r := l.next()
	l.backup()
	return r
}

func (l *lexer) peekSpecial() rune {
	i := strings.IndexAny(l.input[l.pos:], special)
	if i < 0 {
		return eof
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.pos+i:])
	return r
}

func (l *lexer) accept(valid string) bool {
	if strings.ContainsRune(valid, l.next()) {
		return true
	}
	l.backup()
	return false
}

// acceptString consumes a multi-character prefix, unlike accept which matches
// a single rune against a set of them.
func (l *lexer) acceptString(prefix string) bool {
	if strings.HasPrefix(l.input[l.pos:], prefix) {
		l.pos += len(prefix)
		l.width = 0
		return true
	}
	return false
}

// atFence reports whether s opens with a line that is exactly "---", the
// delimiter of the YAML front matter block.
func atFence(s string) bool {
	rest, ok := strings.CutPrefix(s, metadataFence)
	return ok && (rest == "" || strings.HasPrefix(rest, "\n") || strings.HasPrefix(rest, "\r\n"))
}

// atMetadataFence reports whether the lexer sits on a front matter fence.
func (l *lexer) atMetadataFence() bool {
	return l.pos == l.lineStart && atFence(l.input[l.pos:])
}

// atLineComment reports whether the lexer is on a line comment. A run of
// three or more dashes is not one, so that the metadata fence stays text
// wherever it appears away from the start of a file.
func (l *lexer) atLineComment() bool {
	if !strings.HasPrefix(l.input[l.pos:], leftLineComment) {
		return false
	}
	rest := l.input[l.pos+len(leftLineComment):]
	if strings.HasPrefix(rest, "-") {
		return false
	}
	// The scan reaches the second dash of a longer run, so check behind too.
	return l.pos == 0 || l.input[l.pos-1] != '-'
}

// nameless reports whether a marker is followed by nothing that could be a
// name, in which case the marker is plain text.
func (l *lexer) nameless() bool {
	r := l.peek()
	return r == eof || unicode.IsSpace(r)
}

// cutAtWordEnd backs up to the first punctuation or space in the word
// scanned since floor, which is where a name that is not delimited by braces
// ends. It reports whether any name is left, which it is not when the word
// opens with punctuation. Relative recipe paths opening with "./" or "../"
// keep their path separators and internal dots, dashes, and underscores.
func (l *lexer) cutAtWordEnd(floor int) bool {
	word := l.input[floor:l.pos]
	if strings.HasPrefix(word, "./") || strings.HasPrefix(word, "../") {
		for i, r := range word {
			if unicode.IsSpace(r) {
				l.pos = floor + i
				l.width = 0
				return i > 0
			}
			if unicode.IsPunct(r) {
				if r == '/' || r == '-' || r == '_' {
					continue
				}
				if r == '.' && i+1 < len(word) {
					nextRune, _ := utf8.DecodeRuneInString(word[i+1:])
					if !unicode.IsSpace(nextRune) && (!unicode.IsPunct(nextRune) || nextRune == '/' || nextRune == '.') {
						continue
					}
				}
				l.pos = floor + i
				l.width = 0
				return i > 0
			}
		}
		return l.pos > floor
	}
	for i, r := range word {
		if unicode.IsPunct(r) || unicode.IsSpace(r) {
			l.pos = floor + i
			l.width = 0
			return i > 0
		}
	}
	return l.pos > floor
}

// acceptPreparation consumes a "(...)" preparation block immediately following
// an ingredient when the closing parenthesis appears on the same line.
func (l *lexer) acceptPreparation() {
	if !strings.HasPrefix(l.input[l.pos:], leftPreparation) {
		return
	}
	rest := l.input[l.pos+len(leftPreparation):]
	closeIdx := strings.Index(rest, rightPreparation)
	if closeIdx < 0 {
		return
	}
	if nlIdx := strings.Index(rest, "\n"); nlIdx >= 0 && nlIdx < closeIdx {
		return
	}
	l.pos += len(leftPreparation) + closeIdx + len(rightPreparation)
	l.width = 0
}

func (l *lexer) acceptUntil(chars string) {
	if i := strings.IndexAny(l.input[l.pos:], chars); i >= 0 {
		l.pos += i
	} else {
		l.pos = len(l.input)
	}
	l.width = 0
}

func (l *lexer) emit(t itemType) {
	l.items = append(l.items, item{t, l.input[l.start:l.pos]})
	l.start = l.pos
}
