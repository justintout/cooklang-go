package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/justintout/cooklang-go"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [-spec version] recipe.cook\n\nThe parsed recipe is written to stdout as JSON.\nversion is 5, 6, 7, auto or latest.\n", os.Args[0])
	}
	version := flag.String("spec", "latest", "spec version to read the recipe as")
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	b, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		fail(err)
	}
	src := string(b)
	spec, err := resolve(*version, src)
	if err != nil {
		fail(err)
	}

	r, err := spec.Parse(src)
	if err != nil {
		fail(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", os.Args[0], err)
	os.Exit(1)
}

func resolve(version, src string) (cooklang.Spec, error) {
	if strings.EqualFold(version, "auto") {
		return cooklang.Detect(src), nil
	}
	return cooklang.ParseVersion(version)
}
