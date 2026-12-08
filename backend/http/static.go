package http

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/gtsteffaniak/filebrowser/backend/common/settings"
	"github.com/gtsteffaniak/filebrowser/backend/common/utils"
	"github.com/gtsteffaniak/filebrowser/backend/common/version"
)

var templateRenderer *TemplateRenderer

// Every joliro tool shows the same browser tab: the title "joliro" and the hub's koru icon.
// The tab title and icon show in browser history, the tab strip and the task bar, often on a
// computer someone else uses, so they never carry the app's name, a folder or file name, a
// share's title or anything else from the page. No setting overrides them: not the config's
// frontend.name or frontend.favicon, and not a share's title or favicon. The frontend keeps
// the same title once the app is running (frontend/src/utils/tabTitle.ts).
const tabTitle = "joliro"

// The suite's standard icons, as built from frontend/public/img/icons.
const (
	tabIconAsset        = "img/icons/favicon.ico"          // 16, 32 and 48 px, byte-identical to the hub's
	homeScreenIconAsset = "img/icons/apple-touch-icon.png" // 180 px
	appIcon192Asset     = "img/icons/icon-192.png"
	appIcon512Asset     = "img/icons/icon-512.png"
)

// tabHeadTags is the tab title and icon for the small pages the backend writes itself
// (signed out, processing login), so they match the app's own pages.
func tabHeadTags() string {
	return "<title>" + tabTitle + "</title>\n" +
		`<link rel="icon" href="` + config.Server.BaseURL + "public/static/" + tabIconAsset + `" sizes="16x16 32x32 48x48">`
}

type TemplateRenderer struct {
	templates *template.Template
	devMode   bool
}

// Render renders a template document with headers and data
func (t *TemplateRenderer) Render(w http.ResponseWriter, name string, data interface{}) error {
	// If in dev mode, reload templates on every render.
	if t.devMode {
		var err error
		t.templates, err = t.templates.ParseFS(assetFs, "public/index.html")
		if err != nil {
			return fmt.Errorf("error reloading template: %w", err)
		}
	}
	// Set headers
	w.Header().Set("Cache-Control", "no-cache, private, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Accel-Expires", "0")
	w.Header().Set("Transfer-Encoding", "identity")
	// Execute the template with the provided data
	return t.templates.ExecuteTemplate(w, name, data)
}

func handleWithStaticData(w http.ResponseWriter, r *http.Request, d *requestContext, file, contentType string) (int, error) {
	w.Header().Set("Content-Type", contentType)

	// FileBrowser injects its config as an inline <script> in index.html, which a
	// strict "script-src 'self'" blocks. Emit a per-request nonce and allow only
	// that inline script, keeping the rest of the hardened CSP intact. Set here so
	// the baseline CSP in securityHeadersMiddleware (which only fires when no CSP is
	// present) does not override it.
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		return http.StatusInternalServerError, fmt.Errorf("error generating csp nonce: %w", err)
	}
	nonce := base64.StdEncoding.EncodeToString(nonceBytes)
	w.Header().Set("Content-Security-Policy",
		"default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; "+
			"manifest-src 'self' blob:; "+
			"style-src 'self' 'unsafe-inline'; script-src 'self' 'nonce-"+nonce+"'; connect-src 'self'; "+
			"frame-ancestors 'none'; base-uri 'self'; object-src 'none'")
	userSelectedTheme := ""
	versionString := ""
	commitSHAString := ""
	externalLinks := config.Frontend.ExternalLinks
	if settings.Env.IsPlaywright {
		versionString = version.Version
		commitSHAString = version.CommitSHA
	}
	if d.user != nil && d.user.Username != "anonymous" {
		theme, ok := config.Frontend.Styling.CustomThemeOptions[d.user.CustomTheme]
		if ok {
			userSelectedTheme = theme.CssRaw
		}
		versionString = version.Version
		commitSHAString = version.CommitSHA
	} else if !settings.Env.IsPlaywright {
		newExternalLinks := []settings.ExternalLink{}
		// remove version and commit SHA from external links
		for _, link := range externalLinks {
			if link.Title == version.CommitSHA {
				continue
			}
			newExternalLinks = append(newExternalLinks, link)
		}
		externalLinks = newExternalLinks
	}

	defaultThemeColor := "#455a64"
	staticURL := config.Server.BaseURL + "public/static"
	description := config.Frontend.Description
	disableSidebar := false

	// The tab icon is the suite's, whatever the config or a share sets (see tabTitle above).
	favicon := staticURL + "/" + tabIconAsset
	data := make(map[string]interface{})
	disableNavButtons := settings.Config.Frontend.DisableNavButtons
	if d.share != nil && d.shareValid {
		if d.share.Description != "" {
			description = d.share.Description
		}
		if d.share.ShareTheme != "" {
			theme, ok := config.Frontend.Styling.CustomThemeOptions[d.share.ShareTheme]
			if ok {
				userSelectedTheme = theme.CssRaw
			}
		}
		if d.share.ShareTheme != "" {
			theme, ok := config.Frontend.Styling.CustomThemeOptions[d.share.ShareTheme]
			if ok {
				userSelectedTheme = theme.CssRaw
			}
		}
		if d.share.DisableSidebar {
			disableSidebar = true
		}
	}
	// Set login icon URL
	loginIcon := staticURL + "/loginIcon"
	data["htmlVars"] = map[string]interface{}{
		"nonce":             nonce,
		"title":             tabTitle,
		"customCSS":         config.Frontend.Styling.CustomCSSRaw,
		"userSelectedTheme": userSelectedTheme,
		"lightBackground":   config.Frontend.Styling.LightBackground,
		"darkBackground":    config.Frontend.Styling.DarkBackground,
		"staticURL":         staticURL,
		"baseURL":           config.Server.BaseURL,
		"favicon":           favicon,
		"loginIcon":         loginIcon,
		"color":             defaultThemeColor,
		"winIcon":           staticURL + "/" + appIcon192Asset,
		"appIcon":           staticURL + "/" + homeScreenIconAsset,
		"appIcon192":        staticURL + "/" + appIcon192Asset,
		"appIcon512":        staticURL + "/" + appIcon512Asset,
		"description":       description,
	}
	// variables consumed by frontend as json
	data["globalVars"] = map[string]interface{}{
		"name":                 config.Frontend.Name,
		"minSearchLength":      config.Server.MinSearchLength,
		"disableExternal":      config.Frontend.DisableDefaultLinks,
		"darkMode":             settings.Config.UserDefaults.DarkMode,
		"baseURL":              config.Server.BaseURL,
		"version":              versionString,
		"commitSHA":            commitSHAString,
		"signup":               settings.Config.Auth.Methods.PasswordAuth.Signup,
		"noAuth":               config.Auth.Methods.NoAuth,
		"enableThumbs":         !config.Server.DisablePreviews,
		"externalLinks":        externalLinks,
		"externalUrl":          strings.TrimSuffix(config.Server.ExternalUrl, "/"),
		"onlyOfficeUrl":        settings.Config.Integrations.OnlyOffice.Url,
		"oidcAvailable":        config.Auth.Methods.OidcAuth.Enabled,
		"chainfsAvailable":     config.Auth.Methods.ChainFsAuth.Enabled,
		"proxyAvailable":       config.Auth.Methods.ProxyAuth.Enabled,
		"passwordAvailable":    config.Auth.Methods.PasswordAuth.Enabled,
		"mediaAvailable":       settings.MediaEnabled(),
		"muPdfAvailable":       settings.Env.MuPdfAvailable,
		"updateAvailable":      utils.GetUpdateAvailableUrl(),
		"disableNavButtons":    disableNavButtons,
		"userSelectableThemes": config.Frontend.Styling.CustomThemeOptions,
		"enableHeicConversion": config.Integrations.Media.Convert.ImagePreview[settings.HEICImagePreview] && settings.MediaEnabled(),
		"eventBasedThemes":     !config.Frontend.Styling.DisableEventBasedThemes,
		"loginIcon":            loginIcon,
		"disableSidebar":       disableSidebar,
	}

	// Marshal each variable to JSON strings for direct template usage
	globalVarsJSON, err := json.Marshal(data["globalVars"])
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("error marshaling globalVars: %w", err)
	}

	// Replace with JSON strings for direct template usage
	data["globalVars"] = string(globalVarsJSON)

	// Render the template with global variables
	if err := templateRenderer.Render(w, file, data); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}

// setContentType sets the appropriate Content-Type header based on file extension
func setContentType(w http.ResponseWriter, path string) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	// .mjs matters as much as .js. Go's MIME table has no entry for it, so without this
	// case the file falls through to content sniffing and is served as text/plain, and
	// browsers refuse to execute a module script with a non-JavaScript MIME type. That is
	// how the bundled PDF worker failed: it loaded, was rejected on MIME grounds, pdfjs
	// fell back to a "fake worker", and the only visible result was a PDF that would not
	// display. Nothing in the server logs said anything at all.
	case ".js", ".mjs":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	case ".wasm":
		// Same failure mode: WebAssembly.instantiateStreaming rejects anything that is not
		// application/wasm. pdfjs uses wasm for some image decoding.
		w.Header().Set("Content-Type", "application/wasm")
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	case ".gif":
		w.Header().Set("Content-Type", "image/gif")
	case ".webp":
		w.Header().Set("Content-Type", "image/webp")
	case ".ico":
		w.Header().Set("Content-Type", "image/x-icon")
	case ".woff2":
		w.Header().Set("Content-Type", "font/woff2")
	case ".webmanifest":
		w.Header().Set("Content-Type", "application/manifest+json")
	case ".json":
		w.Header().Set("Content-Type", "application/json")
	}
}

// staticAssetHandler serves static assets exactly as the frontend build produces them
func staticAssetHandler(w http.ResponseWriter, r *http.Request) {
	const maxAge = 86400 // 1 day
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%v", maxAge))
	w.Header().Set("Content-Security-Policy", `default-src 'self'; style-src 'unsafe-inline';`)

	// Strip baseURL and /static/ prefix to get clean asset path
	path := r.URL.Path
	path = strings.TrimPrefix(path, config.Server.BaseURL) // Remove /testing/ or other baseURL
	path = strings.TrimPrefix(path, "/")                   // Remove leading slash FIRST
	path = strings.TrimPrefix(path, "static/")             // Then remove static/ prefix

	// Handle special routes that need path mapping
	var assetPath string
	switch path {
	case "favicon.svg", "favicon":
		// Handle custom favicon from filesystem
		if settings.Env.FaviconIsCustom {
			http.ServeFile(w, r, settings.Env.FaviconPath)
			return
		}
		// Use embedded default
		assetPath = settings.Env.FaviconEmbeddedPath
	case "favicon.ico":
		// The suite's tab icon, for browsers that ask for /favicon.ico whatever a page links.
		assetPath = tabIconAsset
	case "manifest.json":
		assetPath = "img/icons/manifest.json"
	case "loginIcon":
		// Handle custom login icon from filesystem
		if settings.Env.LoginIconIsCustom {
			http.ServeFile(w, r, settings.Env.LoginIconPath)
			return
		}
		// Use embedded default
		assetPath = settings.Env.LoginIconEmbeddedPath
	default:
		assetPath = path
	}

	// Try gzipped version first for files that may be compressed
	var fileContents []byte
	var err error

	// Check if gzipped version exists
	if strings.HasSuffix(assetPath, ".js") || strings.HasSuffix(assetPath, ".woff2") {
		gzPath := assetPath + ".gz"
		fileContents, err = fs.ReadFile(assetFs, gzPath)
		if err == nil {
			// Gzipped version exists, serve it
			setContentType(w, assetPath)
			w.Header().Set("Content-Encoding", "gzip")
			_, err = w.Write(fileContents)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
	}

	// Serve uncompressed version
	fileContents, err = fs.ReadFile(assetFs, assetPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	setContentType(w, assetPath)
	_, err = w.Write(fileContents)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request, d *requestContext) (int, error) {
	if r.Method != http.MethodGet {
		return http.StatusNotFound, nil
	}
	return handleWithStaticData(w, r, d, "index.html", "text/html")
}
