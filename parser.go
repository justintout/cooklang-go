package cooklang

import (
	"fmt"
	"io"
	"os"
)

// Parse parses input as a Cooklang recipe using the latest spec version.
func Parse(input string) (Recipe, error) {
	return latest.Parse(input)
}

// ParseReader reads and parses a Cooklang recipe from r using the latest spec
// version.
func ParseReader(r io.Reader) (Recipe, error) {
	return latest.ParseReader(r)
}

// ParseFile reads and parses the Cooklang recipe file at path using the latest
// spec version.
func ParseFile(path string) (Recipe, error) {
	return latest.ParseFile(path)
}

// Parse parses input as a Cooklang recipe under spec s.
func (s Spec) Parse(input string) (Recipe, error) {
	if !s.known() {
		return Recipe{}, fmt.Errorf("unknown spec version %d", int(s))
	}
	l := newLexer(input, s)
	recipe := Recipe{
		Metadata: make(Metadata),
		Steps:    make([]Step, 0),
	}
	var step Step
	var note *Note
	// A step is a paragraph: a blank line ends it, while a single line break
	// inside it renders as a space and keeps the step going. Before version 7
	// every line was its own step, so there a newline ends the step instead.
	lineSteps := s == SpecV5
	lineBreak := false
	forcedBreak := false

	flush := func() {
		if !step.IsZero() {
			recipe.AddStep(step)
		}
		if note != nil {
			recipe.AddNote(*note)
			note = nil
		}
		step = Step{}
		lineBreak = false
		forcedBreak = false
	}

	for it := l.nextItem(); it.typ != itemEOF; it = l.nextItem() {
		switch it.typ {
		case itemMetadata:
			recipe.Metadata.Add(it.val)
		case itemFrontMatter:
			if err := recipe.Metadata.parseYAML(it.val); err != nil {
				return Recipe{}, err
			}
		case itemComment:
		case itemSection:
			flush()
			recipe.AddSection(NewSection(it.val))
		case itemNote:
			if !step.IsZero() {
				flush()
			}
			if note == nil {
				n := NewNote(it.val)
				note = &n
			} else if forcedBreak {
				note.Value += "\n" + it.val
			} else if lineBreak {
				note.Value += " " + it.val
			} else {
				note.Value += it.val
			}
			lineBreak = false
			forcedBreak = false
		case itemLineBreak:
			if forcedBreak {
				if note != nil {
					note.Value += "\n"
				} else if !step.IsZero() {
					step.addJoinedText(NewText("\n"))
				}
			}
			forcedBreak = true
			lineBreak = false
		case itemText:
			if note != nil {
				if forcedBreak {
					note.Value += "\n" + it.val
				} else if lineBreak {
					note.Value += " " + it.val
				} else {
					note.Value += it.val
				}
				lineBreak = false
				forcedBreak = false
				continue
			}
			text := NewText(it.val)
			if forcedBreak {
				text.Value = "\n" + text.Value
			} else if lineBreak {
				text.Value = " " + text.Value
			}
			step.addJoinedText(text)
			lineBreak = false
			forcedBreak = false
		case itemIngredient:
			if note != nil {
				flush()
			}
			if forcedBreak {
				step.addJoinedText(NewText("\n"))
				forcedBreak = false
			}
			step.Add(NewIngredient(it.val))
			lineBreak = false
		case itemCookware:
			if note != nil {
				flush()
			}
			if forcedBreak {
				step.addJoinedText(NewText("\n"))
				forcedBreak = false
			}
			step.Add(NewCookware(it.val))
			lineBreak = false
		case itemTimer:
			if note != nil {
				flush()
			}
			if forcedBreak {
				step.addJoinedText(NewText("\n"))
				forcedBreak = false
			}
			step.Add(NewTimer(it.val))
			lineBreak = false
		case itemStep:
			if step.IsZero() && note == nil {
				continue
			}
			if lineBreak || forcedBreak || lineSteps {
				flush()
				continue
			}
			lineBreak = true
		}
	}
	// The last line of a file need not end with a newline, so flush any
	// trailing step or note here.
	flush()

	return recipe, nil
}

// ParseReader reads and parses a Cooklang recipe from r under spec s.
func (s Spec) ParseReader(r io.Reader) (Recipe, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return Recipe{}, fmt.Errorf("read recipe: %w", err)
	}
	return s.Parse(string(b))
}

// ParseFile reads and parses the Cooklang recipe file at path under spec s.
func (s Spec) ParseFile(path string) (Recipe, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Recipe{}, fmt.Errorf("read %q: %w", path, err)
	}
	return s.Parse(string(b))
}
