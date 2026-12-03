package static

import "embed"

//go:embed *
var FS embed.FS

//go:embed 404.html
var FourOhFour []byte
