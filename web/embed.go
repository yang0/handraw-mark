package web

import "embed"

//go:embed index.html render.html orb.html overlay.html gif.html css js img vendor fonts stickers locales
var FS embed.FS
