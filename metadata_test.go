package cooklang_test

import (
	"maps"
	"reflect"
	"testing"

	"github.com/justintout/cooklang-go"
)

func TestMetadataAdd(t *testing.T) {
	var m cooklang.Metadata
	m.Add("one: thing")
	if v, ok := m["one"]; !ok || v != "thing" {
		t.Errorf(`expected key/value "one: thing", got: %+v`, m)
	}
	m.Add("   another:      different thing     ")

	if one, ok := m["one"]; !ok || one != "thing" {
		t.Errorf(`key/value "one: thing" changed by Add call: %+v`, m)
	}
	if v, ok := m["another"]; !ok || v != "different thing" {
		t.Errorf(`expected new key/value "another: different thing", got: %+v`, m)
	}

	m.Add("one: actually this thing")
	if v, ok := m["one"]; !ok || v != "actually this thing" {
		t.Errorf(`expected updated key/value "one: actually this thing", got: %+v`, m)
	}

	m.Add("   ")
	if _, ok := m[""]; ok {
		t.Errorf("blank input inserted empty key: %+v", m)
	}
}

func TestYAMLFrontMatter(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   map[string]string
	}{
		{
			name: "lists, comments, quoted strings, numbers, and nested maps",
			source: "---\n" +
				"# comment\n" +
				"title: \"Pasta: Quick & Easy\"\n" +
				"servings: 4\n" +
				"tags:\n" +
				"  - pasta\n" +
				"  - quick\n" +
				"time:\n" +
				"  prep: 10 minutes\n" +
				"  cook: 15 minutes\n" +
				"notes: |\n" +
				"  Line one.\n" +
				"  Line two.\n" +
				"---\n\n" +
				"Boil @water{1%l}.\n",
			want: map[string]string{
				"title":     "Pasta: Quick & Easy",
				"servings":  "4",
				"tags":      "pasta, quick",
				"time.prep": "10 minutes",
				"time.cook": "15 minutes",
				"notes":     "Line one.\nLine two.",
			},
		},
		{
			name:   "flow sequence and null value",
			source: "---\ntags: [vegan, spicy]\nauthor:\n---\n\nAdd @salt.\n",
			want: map[string]string{
				"tags":   "vegan, spicy",
				"author": "",
			},
		},
		{
			name:   "comment-only front matter",
			source: "---\n# nothing here\n---\n\nAdd @salt.\n",
			want:   map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := cooklang.Parse(tt.source)
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}
			if !maps.Equal(map[string]string(r.Metadata), tt.want) {
				t.Errorf("got metadata %#v, want %#v", r.Metadata, tt.want)
			}
			if len(r.Steps) != 1 {
				t.Errorf("got %d steps, want 1", len(r.Steps))
			}
		})
	}
}

func TestMetadataHelpers(t *testing.T) {
	src := `---
title: Classic Pasta
tags:
  - pasta
  - quick
  - italian
source:
  name: Grandma's Cookbook
  author: Nonna
  url: https://example.com/pasta
---

Boil @pasta{200%g}.
`
	r, err := cooklang.Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	wantTags := []string{"pasta", "quick", "italian"}
	if !reflect.DeepEqual(r.Metadata.Tags(), wantTags) {
		t.Errorf("Tags() = %v, want %v", r.Metadata.Tags(), wantTags)
	}
	wantSource := cooklang.Source{
		Name:   "Grandma's Cookbook",
		Author: "Nonna",
		URL:    "https://example.com/pasta",
	}
	if got := r.Metadata.Source(); got != wantSource {
		t.Errorf("Source() = %+v, want %+v", got, wantSource)
	}
	wantMap := map[string]string{
		"name":   "Grandma's Cookbook",
		"author": "Nonna",
		"url":    "https://example.com/pasta",
	}
	if !maps.Equal(r.Metadata.Map("source"), wantMap) {
		t.Errorf("Map(\"source\") = %v, want %v", r.Metadata.Map("source"), wantMap)
	}
}

func TestYAMLFrontMatterErrors(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{"invalid YAML syntax", "---\ntags: [unclosed\n---\n\nAdd @salt.\n"},
		{"non-mapping sequence", "---\n- one\n- two\n---\n\nAdd @salt.\n"},
		{"bare scalar without colon", "---\njust text\n---\n\nAdd @salt.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := cooklang.Parse(tt.source); err == nil {
				t.Errorf("expected error for %q", tt.source)
			}
		})
	}
}
