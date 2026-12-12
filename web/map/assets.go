package mapassets

import "embed"

//go:embed index.html style.css app.js workspace.js telegram-expand.js landing.html landing.en.html landing.css logo.jpg privacy.html privacy.css dish-added.webp low-rating.webp mid-rating.webp top-rating.webp match-cat.webp match-cat-loop.webp
var FS embed.FS
