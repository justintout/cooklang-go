# `cooktui`
> Read parsed recipes in the terminal

Pass `.cook` files or directories. Directories are searched for `.cook` files.
With more than one recipe you pick from a filterable list; with one, it opens
directly. Each recipe shows its metadata, ingredients and cookware in order of
first use, and its numbered steps.

```
$ go run ./cmd/cooktui ~/recipes
$ go run ./cmd/cooktui -spec auto ../pcook
```

`-spec` takes the same versions as `pcook`.

Keys: `enter` opens a recipe, `/` filters the list, arrows or `j`/`k` scroll,
`esc` goes back, `q` quits.
