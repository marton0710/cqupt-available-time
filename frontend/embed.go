// Package frontend 将 Vite 生成的页面和静态资源打包到 Go 可执行文件中。
package frontend

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist
var assets embed.FS

// Handler 以内嵌 dist 目录为站点根目录，同时提供没课约与 API 文档资源。
func Handler() http.Handler {
	root, err := fs.Sub(assets, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(root))
}
