package web

import "embed"

// Dist 是 Vite 构建产物；构建前请先 npm run build:web。
//
//go:embed dist
var Dist embed.FS
