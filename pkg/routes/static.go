// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package routes

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"text/template"

	"code.vikunja.io/api/frontend"
	"code.vikunja.io/api/pkg/config"

	etaggenerator "github.com/hhsnopek/etag"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	indexFile               = `index.html`
	rootPath                = `dist/`
	cacheControlMax         = `public, max-age=31536000, s-maxage=31536000, immutable`
	cacheControlNone        = `public, max-age=0, s-maxage=0, must-revalidate`
	configScriptTagTemplate = `
<script>
	window.SENTRY_ENABLED = {{ .SENTRY_ENABLED }}
	window.SENTRY_DSN = '{{ .SENTRY_DSN }}'
	window.CUSTOM_LOGO_URL = '{{ .CUSTOM_LOGO_URL }}'
	window.CUSTOM_LOGO_URL_DARK = '{{ .CUSTOM_LOGO_URL_DARK }}'
</script>`
)

// Build artifacts carry no secrets, unlike SPA routes and query strings.
const staticAssetLogPathKey = `static_asset_log_path`

// Because the files are embedded into the final binary, we can be absolutely sure the etag will never change
// and we can cache its generation pretty heavily.
var etagCache = make(map[string]string)
var etagLock sync.Mutex
var scriptConfigString string
var scriptConfigStringLock sync.Mutex

func serveIndexFile(c *echo.Context, assetFs http.FileSystem) (err error) {
	index, err := assetFs.Open(path.Join(rootPath, indexFile))
	if err != nil {
		return err
	}
	defer index.Close()

	if scriptConfigString == "" {

		scriptConfigStringLock.Lock()
		defer scriptConfigStringLock.Unlock()

		// replace config variables
		tmpl, err := template.New("config").Parse(configScriptTagTemplate)
		if err != nil {
			return err
		}
		var tplOutput bytes.Buffer
		data := make(map[string]string)

		data["SENTRY_ENABLED"] = "false"
		if config.SentryFrontendEnabled.GetBool() {
			data["SENTRY_ENABLED"] = "true"
		}
		data["SENTRY_DSN"] = config.SentryFrontendDsn.GetString()
		data["CUSTOM_LOGO_URL"] = config.ServiceCustomLogoURL.GetString()
		data["CUSTOM_LOGO_URL_DARK"] = config.ServiceCustomLogoURLDark.GetString()

		err = tmpl.Execute(&tplOutput, data)
		if err != nil {
			return err
		}
		scriptConfig := tplOutput.String()

		buf := bytes.Buffer{}
		_, err = buf.ReadFrom(index)
		if err != nil {
			return err
		}

		scriptConfigString = strings.ReplaceAll(buf.String(), `<div id="app"></div>`, `<div id="app"></div>`+scriptConfig)
		scriptConfigString = injectAPIURL(scriptConfigString, config.ServicePublicURL.GetString())
	}

	reader := strings.NewReader(scriptConfigString)

	info, err := index.Stat()
	if err != nil {
		return err
	}

	serveFile(c, path.Join(rootPath, indexFile), reader, info, "")
	return nil
}

// injectAPIURL points the frontend at the public URL. The frontend appends the
// /api/vN suffix itself; an empty value means the frontend's own origin.
func injectAPIURL(index, publicURL string) string {
	apiURL := template.JSEscapeString(strings.TrimSuffix(publicURL, "/"))
	return strings.Replace(index, "window.API_URL = ''", "window.API_URL = '"+apiURL+"'", 1)
}

// Copied from echo's middleware.StaticWithConfig simplified and adjusted for caching
func static() echo.MiddlewareFunc {
	assetFs := http.FS(frontend.Files)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) (err error) {
			p := c.Request().URL.Path
			if strings.HasPrefix(p, "/api/") {
				return next(c)
			}
			if strings.HasSuffix(c.Path(), "*") { // When serving from a group, e.g. `/static*`.
				p = c.Param("*")
			}
			// Both arrive decoded (path params through RouterConfig.UnescapePathParamValues) -
			// decoding again 500s on a literal `%` and promotes an encoded `%2f` to a separator.
			name := path.Join(rootPath, path.Clean("/"+p)) // "/"+ for security

			file, err := assetFs.Open(name)
			if err != nil {
				if !os.IsNotExist(err) {
					return err
				}

				// file with that path did not exist, so we continue down in middleware/handler chain, hoping that we end up in
				// handler that is meant to handle this request
				if err = next(c); err == nil {
					return err
				}

				var he echo.HTTPStatusCoder
				if !errors.As(err, &he) || he.StatusCode() != http.StatusNotFound {
					return err
				}

				// Handle all other requests with the index file
				return serveIndexFile(c, assetFs)
			}

			defer file.Close()

			info, err := file.Stat()
			if err != nil {
				return err
			}

			if info.IsDir() {
				return serveIndexFile(c, assetFs)
			}

			etag, err := generateEtag(file, name)
			if err != nil {
				return err
			}

			c.Set(staticAssetLogPathKey, "/"+strings.TrimPrefix(name, rootPath))
			serveFile(c, name, file, info, etag)
			return nil
		}
	}
}

func generateEtag(file http.File, name string) (etag string, err error) {
	etagLock.Lock()
	defer etagLock.Unlock()
	etag, has := etagCache[name]
	if !has {
		buf := bytes.Buffer{}
		_, err = buf.ReadFrom(file)
		if err != nil {
			return "", err
		}
		if _, err = file.Seek(0, io.SeekStart); err != nil {
			return "", err
		}
		etag = etaggenerator.Generate(buf.Bytes(), true)
		etagCache[name] = etag
	}

	return etag, nil
}

func getCacheControlHeader(name string) string {
	// Vite puts a hash into the names of all files in assets/, workbox its version into the directory name.
	if strings.HasPrefix(name, rootPath+"assets/") || strings.HasPrefix(name, rootPath+"workbox-") {
		return cacheControlMax
	}

	return cacheControlNone
}

func serveFile(c *echo.Context, name string, file io.ReadSeeker, info os.FileInfo, etag string) {

	c.Response().Header().Set("Server", "Vikunja")
	c.Response().Header().Set("Vary", "Accept-Encoding")
	if etag != "" {
		c.Response().Header().Set("Etag", etag)
	}
	c.Response().Header().Set("Cache-Control", getCacheControlHeader(name))

	http.ServeContent(c.Response(), c.Request(), info.Name(), info.ModTime(), file)
}

func setupStaticFrontendFilesHandler(e *echo.Echo) {
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Level:     6,
		MinLength: 256,
		Skipper: func(c *echo.Context) bool {
			return strings.HasPrefix(c.Path(), "/api/")
		},
	}))

	e.Use(static())
}
