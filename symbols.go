package cooklang

const (
	eof rune = -1

	leftLineComment   = "--"
	leftBlockComment  = "[-"
	rightBlockComment = "-]"

	metadataFence = "---"
	leftMetadata  = ">>"

	leftIngredient = "@"
	leftCookware   = "#"
	leftTimer      = "~"

	leftQuantity    = "{"
	rightQuantity   = "}"
	dividerQuantity = "%"

	leftSection      = "="
	leftNote         = ">"
	optionalMarker   = "?"
	leftPreparation  = "("
	rightPreparation = ")"
	lineBreakMarker  = `\`
)
