package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/justintout/cooklang-go"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [-spec version] path...\n\nEach path is a .cook file or a directory searched for them.\nversion is 5, 6, 7, auto or latest.\n", os.Args[0])
	}
	version := flag.String("spec", "latest", "spec version to read the recipes as")
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(1)
	}

	paths, err := findRecipes(flag.Args())
	if err != nil {
		fail(err)
	}
	if len(paths) == 0 {
		fail(fmt.Errorf("no .cook files found"))
	}
	var items []list.Item
	for _, p := range paths {
		r, err := load(p, *version)
		if err != nil {
			fail(err)
		}
		items = append(items, r)
	}

	if _, err := tea.NewProgram(newModel(items)).Run(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", os.Args[0], err)
	os.Exit(1)
}

// findRecipes expands the arguments into the .cook files they name. A file
// named directly is kept whatever its extension.
func findRecipes(args []string) ([]string, error) {
	var paths []string
	for _, a := range args {
		err := filepath.WalkDir(a, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if p == a && !d.IsDir() || !d.IsDir() && filepath.Ext(p) == ".cook" {
				paths = append(paths, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return paths, nil
}

// recipe is a parsed recipe as an entry in the list.
type recipe struct {
	cooklang.Recipe
	path string
}

func (r recipe) Title() string       { return r.Name }
func (r recipe) Description() string { return r.path }
func (r recipe) FilterValue() string { return r.Name }

func load(path, version string) (recipe, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return recipe{}, err
	}
	src := string(b)
	spec, err := resolve(version, src)
	if err != nil {
		return recipe{}, err
	}
	r, err := cooklang.ParseSpec(src, spec)
	if err != nil {
		return recipe{}, fmt.Errorf("%s: %v", path, err)
	}
	r.Name = r.Metadata["title"]
	if r.Name == "" {
		r.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return recipe{Recipe: r, path: path}, nil
}

// resolve reports the spec version to read src as, the same way pcook does.
func resolve(version, src string) (cooklang.Spec, error) {
	switch strings.ToLower(version) {
	case "5", "6":
		return cooklang.SpecV5, nil
	case "7", "latest":
		return cooklang.SpecV7, nil
	case "auto":
		return cooklang.Detect(src), nil
	}
	return 0, fmt.Errorf("unknown spec version %q", version)
}

type model struct {
	list    list.Model
	page    viewport.Model
	reading bool
	width   int
}

func newModel(items []list.Item) model {
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Recipes"
	m := model{list: l, page: viewport.New()}
	m.page.SoftWrap = true
	// With one recipe there is nothing to choose, so open it.
	m.reading = len(items) == 1
	return m
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.list.SetSize(msg.Width, msg.Height)
		m.page.SetWidth(msg.Width)
		m.page.SetHeight(msg.Height - 1)
		m.setPage()
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.reading {
			switch msg.String() {
			case "q":
				return m, tea.Quit
			case "esc", "backspace", "h", "left":
				if len(m.list.Items()) > 1 {
					m.reading = false
					return m, nil
				}
			}
			var cmd tea.Cmd
			m.page, cmd = m.page.Update(msg)
			return m, cmd
		}
		if msg.String() == "enter" && m.list.FilterState() != list.Filtering {
			m.reading = true
			m.setPage()
			return m, nil
		}
	}
	var cmd tea.Cmd
	if m.reading {
		m.page, cmd = m.page.Update(msg)
	} else {
		m.list, cmd = m.list.Update(msg)
	}
	return m, cmd
}

// setPage fills the viewport with the selected recipe.
func (m *model) setPage() {
	r, ok := m.list.SelectedItem().(recipe)
	if !ok {
		return
	}
	m.page.SetContent(render(r.Recipe, m.width))
	m.page.GotoTop()
}

func (m model) View() tea.View {
	var s string
	if m.reading {
		s = m.page.View() + "\n" + help.Render(m.footer())
	} else {
		s = m.list.View()
	}
	v := tea.NewView(s)
	v.AltScreen = true
	return v
}

func (m model) footer() string {
	s := "↑/↓ scroll • q quit"
	if len(m.list.Items()) > 1 {
		s = "↑/↓ scroll • esc back • q quit"
	}
	return fmt.Sprintf("%s • %3.f%%", s, m.page.ScrollPercent()*100)
}
