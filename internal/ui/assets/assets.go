package assets

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

func Dist() (fs.FS, error) {
	return fs.Sub(dist, "dist")
}

func Built() bool {
	_, err := dist.Open("dist/index.html")
	return err == nil
}
