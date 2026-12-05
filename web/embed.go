package web

import "embed"

// Files 是内嵌的静态 Web 资源（原生 HTML/CSS/JS，无构建步骤）。
//
//go:embed index.html app.js styles.css
var Files embed.FS
