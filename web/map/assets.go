package mapassets

import "embed"

//go:embed index.html style.css app.js privacy.html privacy.css
var FS embed.FS
