package cooklang

import "strings"

const special = "@#~{}\n"

// lexStart checks for v7 YAML front matter at the very beginning of the input;
// a "---" line anywhere else is ordinary text.
func lexStart(l *lexer) stateFn {
	if l.spec == SpecV7 && l.atMetadataFence() {
		l.pos += len(metadataFence)
		l.accept("\n")
		l.start = l.pos
		// The fence counts as a line of its own so lexFrontMatter recognizes
		// a closing fence that follows immediately.
		l.lineStart = l.pos
		return lexFrontMatter
	}
	return lexText
}

func lexText(l *lexer) stateFn {
	for {
		// Version 5 metadata is a ">> key: value" line, wherever it appears.
		// The marker is dropped here so the token holds the same "key: value"
		// text that front matter holds under version 7.
		if l.spec == SpecV5 && l.pos == l.lineStart && strings.HasPrefix(l.input[l.pos:], leftMetadata) {
			l.pos += len(leftMetadata)
			l.start = l.pos
			l.acceptUntil("\n")
			if l.pos > l.start {
				l.emit(itemMetadata)
				return lexText
			}
			continue
		}
		if l.pos == l.lineStart && strings.HasPrefix(l.input[l.pos:], leftSection) {
			l.start = l.pos
			return lexSection
		}
		if l.pos == l.lineStart && strings.HasPrefix(l.input[l.pos:], leftNote) && !strings.HasPrefix(l.input[l.pos:], leftMetadata) {
			l.start = l.pos
			return lexNote
		}
		if strings.HasPrefix(l.input[l.pos:], lineBreakMarker+"\n") {
			if l.pos > l.start {
				l.emit(itemText)
			}
			l.acceptString(lineBreakMarker + "\n")
			l.emit(itemLineBreak)
			l.lineStart = l.pos
			return lexText
		}
		if strings.HasPrefix(l.input[l.pos:], leftIngredient) {
			if l.pos > l.start {
				l.emit(itemText)
			}
			l.start = l.pos
			return lexIngredient
		}
		if strings.HasPrefix(l.input[l.pos:], leftCookware) {
			if l.pos > l.start {
				l.emit(itemText)
			}
			l.start = l.pos
			return lexCookware
		}
		if strings.HasPrefix(l.input[l.pos:], leftTimer) {
			if l.pos > l.start {
				l.emit(itemText)
			}
			l.start = l.pos
			return lexTimer
		}
		if l.atLineComment() {
			if l.pos > l.start {
				l.emit(itemText)
			}
			l.start = l.pos
			return lexLineComment
		}
		if strings.HasPrefix(l.input[l.pos:], leftBlockComment) {
			if l.pos > l.start {
				l.emit(itemText)
			}
			l.start = l.pos
			return lexBlockComment
		}
		if strings.HasPrefix(l.input[l.pos:], "\n") {
			if l.pos > l.start {
				l.emit(itemText)
			}
			l.accept("\n")
			l.emit(itemStep)
			l.lineStart = l.pos
			return lexText
		}
		if l.next() == eof {
			break
		}
	}
	if l.pos > l.start {
		l.emit(itemText)
	}
	return nil
}

func lexLineComment(l *lexer) stateFn {
	l.acceptString(leftLineComment)
	l.acceptUntil("\n")
	l.emit(itemComment)
	return lexText
}

// lexBlockComment reads a "[- ... -]" comment. The text of one may hold
// dashes and brackets, so the scan looks for the two characters "-]" rather
// than for the first of either; a comment left open runs to the end of the
// input.
func lexBlockComment(l *lexer) stateFn {
	l.acceptString(leftBlockComment)
	if i := strings.Index(l.input[l.pos:], rightBlockComment); i >= 0 {
		l.pos += i + len(rightBlockComment)
	} else {
		l.pos = len(l.input)
	}
	l.width = 0
	l.emit(itemComment)
	return lexText
}

// lexFrontMatter reads the YAML front matter block that a recipe may open
// with: everything between the opening "---" line and the closing "---" line
// (or EOF) is emitted as a single itemFrontMatter token.
func lexFrontMatter(l *lexer) stateFn {
	for {
		if l.atMetadataFence() {
			if l.pos > l.start {
				l.emit(itemFrontMatter)
			}
			l.pos += len(metadataFence)
			l.start = l.pos
			l.lineStart = l.pos
			return lexText
		}
		r := l.next()
		if r == eof {
			if l.pos > l.start {
				l.emit(itemFrontMatter)
			}
			return nil
		}
		if r == '\n' {
			l.lineStart = l.pos
		}
	}
}

func lexSection(l *lexer) stateFn {
	for l.peek() != '\n' && l.peek() != eof {
		if l.atLineComment() || strings.HasPrefix(l.input[l.pos:], leftBlockComment) {
			break
		}
		l.next()
	}
	val := strings.TrimSpace(l.input[l.start:l.pos])
	val = strings.Trim(val, leftSection)
	val = strings.TrimSpace(val)
	l.items = append(l.items, item{itemSection, val})
	l.start = l.pos
	return lexText
}

func lexNote(l *lexer) stateFn {
	l.acceptString(leftNote)
	for l.accept(" \t") {
	}
	l.start = l.pos
	for l.peek() != '\n' && l.peek() != eof {
		if strings.HasPrefix(l.input[l.pos:], lineBreakMarker+"\n") {
			break
		}
		if l.atLineComment() || strings.HasPrefix(l.input[l.pos:], leftBlockComment) {
			break
		}
		l.next()
	}
	l.emit(itemNote)
	return lexText
}

func lexIngredient(l *lexer) stateFn {
	return lexMarker(l, leftIngredient, itemIngredient)
}

func lexCookware(l *lexer) stateFn {
	return lexMarker(l, leftCookware, itemCookware)
}

func lexTimer(l *lexer) stateFn {
	return lexMarker(l, leftTimer, itemTimer)
}

// lexMarker reads a "@name", "#name" or "~name" item. A marker with no name
// after it is ordinary text.
func lexMarker(l *lexer, marker string, typ itemType) stateFn {
	l.acceptString(marker)
	if typ == itemIngredient || typ == itemCookware {
		l.accept(optionalMarker)
	}
	if l.nameless() {
		l.emit(itemText)
		return lexText
	}
	return lexQuantifiedItem(l, typ)
}

func lexQuantifiedItem(l *lexer, typ itemType) stateFn {
	nameStart := l.pos
	l.acceptUntil(" " + leftQuantity + "\n")
	if l.accept(leftQuantity) {
		l.acceptUntil(rightQuantity)
		l.accept(rightQuantity)
		if typ == itemIngredient {
			l.acceptPreparation()
		}
		l.emit(typ)
		return lexText
	}
	if l.peek() == '\n' || l.peek() == eof {
		if !l.cutAtWordEnd(nameStart) {
			l.emit(itemText)
			return lexText
		}
		if typ == itemIngredient {
			l.acceptPreparation()
		}
		l.emit(typ)
		return lexText
	}
	if p := l.pos; l.accept(" ") {
		if l.peekSpecial() != '{' {
			// Single-word default amount item: the space belongs to the text
			// that follows, not to the name.
			l.pos = p
			l.width = 0
			if !l.cutAtWordEnd(nameStart) {
				l.emit(itemText)
				return lexText
			}
			if typ == itemIngredient {
				l.acceptPreparation()
			}
			l.emit(typ)
			return lexText
		}
	}
	l.acceptUntil(rightQuantity)
	l.accept(rightQuantity)
	if typ == itemIngredient {
		l.acceptPreparation()
	}
	l.emit(typ)
	return lexText
}
