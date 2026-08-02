package handler

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	immutableCacheControl = "public, max-age=31536000, immutable"
	shellCacheControl     = "no-cache"
)

var compressible = map[string]bool{
	".js": true, ".css": true, ".html": true, ".svg": true,
	".json": true, ".map": true, ".txt": true,
}

type compressedAsset struct {
	body []byte
	etag string
}

func precompress(assets fs.FS) map[string]compressedAsset {
	out := make(map[string]compressedAsset)

	_ = fs.WalkDir(assets, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !compressible[path.Ext(name)] {
			return nil
		}
		raw, err := fs.ReadFile(assets, name)
		if err != nil {
			return nil
		}

		var buffer bytes.Buffer
		writer, err := gzip.NewWriterLevel(&buffer, gzip.BestCompression)
		if err != nil {
			return nil
		}
		if _, err := writer.Write(raw); err != nil || writer.Close() != nil {
			return nil
		}

		if buffer.Len() >= len(raw) {
			return nil
		}

		sum := sha256.Sum256(raw)
		out[name] = compressedAsset{
			body: buffer.Bytes(),
			etag: `"` + hex.EncodeToString(sum[:16]) + `"`,
		}
		return nil
	})

	return out
}

func acceptsGzip(request *http.Request) bool {
	return strings.Contains(request.Header.Get("Accept-Encoding"), "gzip")
}

func Static(assets fs.FS, built bool) gin.HandlerFunc {
	shell, shellErr := fs.ReadFile(assets, "index.html")
	sum := sha256.Sum256(shell)
	shellETag := `"` + hex.EncodeToString(sum[:16]) + `"`

	compressed := map[string]compressedAsset{}
	if built {
		compressed = precompress(assets)
	}

	return func(context *gin.Context) {
		if !built {
			context.String(
				http.StatusServiceUnavailable,
				"the frontend was not built into this binary; run `npm run build` in web/ and rebuild",
			)
			return
		}

		requested := strings.TrimPrefix(path.Clean(context.Request.URL.Path), "/")
		if requested == "" || requested == "." {
			serveShell(context, shell, shellErr, shellETag)
			return
		}

		file, err := assets.Open(requested)
		if err != nil {
			serveShell(context, shell, shellErr, shellETag)
			return
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil || info.IsDir() {
			serveShell(context, shell, shellErr, shellETag)
			return
		}

		if strings.HasPrefix(requested, "assets/") {
			context.Header("Cache-Control", immutableCacheControl)
		} else {
			context.Header("Cache-Control", shellCacheControl)
		}

		context.Header("Vary", "Accept-Encoding")

		if asset, ok := compressed[requested]; ok && acceptsGzip(context.Request) {
			context.Header("Content-Encoding", "gzip")
			context.Header("ETag", asset.etag)
			http.ServeContent(
				context.Writer, context.Request, info.Name(),
				time.Time{}, bytes.NewReader(asset.body),
			)
			return
		}

		seeker, ok := file.(io.ReadSeeker)
		if !ok {
			context.Status(http.StatusInternalServerError)
			return
		}
		http.ServeContent(
			context.Writer, context.Request, info.Name(), info.ModTime(), seeker,
		)
	}
}

func serveShell(context *gin.Context, shell []byte, shellErr error, etag string) {
	if shellErr != nil {
		context.String(http.StatusInternalServerError, "index.html is missing")
		return
	}

	context.Header("Cache-Control", shellCacheControl)
	context.Header("ETag", etag)
	context.Header("Vary", "Accept-Encoding")

	if match := context.GetHeader("If-None-Match"); match == etag {
		context.Status(http.StatusNotModified)
		return
	}

	context.Data(http.StatusOK, "text/html; charset=utf-8", shell)
}
