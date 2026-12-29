package session

import (
	"cmp"
	"context"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const webURL = "https://chat.zalo.me/"

var (
	scriptPattern  = regexp.MustCompile(`<script[^>]+src=["']([^"']+\.js)["']`)
	bundlePattern  = regexp.MustCompile(`__ZaBUNDLENAME__\s*=\s*['"](\w+)['"]`)
	configPattern  = regexp.MustCompile(`/default-embed-render\.[0-9a-f]+\.js$`)
	versionPattern = regexp.MustCompile(`\bapiVersion:(\d+)`)
	typePattern    = regexp.MustCompile(`\bapiType:(?:"embed"===__ZaBUNDLENAME__\?(\d+):(\d+)|(\d+))`)
)

type apiVersion struct{ kind, version int }

// knownVersions remembers scripts by address. The address has a hash of the content in it, so it never goes stale.
var knownVersions sync.Map

// DetectVersion reads the API type and version from Zalo Web's page, unless they are set already. If that fails it uses
// the defaults: an old version still works for a while.
func (s *Session) DetectVersion(ctx context.Context) {
	if s.APIType <= 0 || s.APIVersion <= 0 {
		found := s.findVersion(ctx)
		if found.kind == 0 {
			s.Log.Warn("zalo: API version not found, using the default", "type", DefaultAPIType, "version", DefaultAPIVersion)
		}
		s.APIType = cmp.Or(max(s.APIType, 0), found.kind, DefaultAPIType)
		s.APIVersion = cmp.Or(max(s.APIVersion, 0), found.version, DefaultAPIVersion)
	}
}

func (s *Session) findVersion(ctx context.Context) apiVersion {
	page, err := s.Do(ctx, Request{URL: webURL, Header: withBrowser(map[string]string{
		"Accept":                    acceptPage,
		"Cache-Control":             "max-age=0",
		"Priority":                  "u=0, i",
		"Sec-Fetch-Dest":            "document",
		"Sec-Fetch-Mode":            "navigate",
		"Sec-Fetch-Site":            "none",
		"Sec-Fetch-User":            "?1",
		"Upgrade-Insecure-Requests": "1",
	})})
	if err != nil || page.Check() != nil {
		return apiVersion{}
	}
	html := string(page.Body)
	bundle := "WEB"
	if match := bundlePattern.FindStringSubmatch(html); match != nil {
		bundle = match[1]
	}
	scripts := listScripts(html)
	for _, address := range scripts {
		if known, ok := knownVersions.Load(address); ok {
			return known.(apiVersion)
		}
	}
	for _, address := range scripts {
		script, err := s.Do(ctx, Request{URL: address, Header: withBrowser(map[string]string{
			"Accept":         "*/*",
			"Sec-Fetch-Dest": "script",
			"Sec-Fetch-Mode": "no-cors",
			"Sec-Fetch-Site": "cross-site",
		})})
		if err != nil || script.Check() != nil {
			continue
		}
		if found := parseVersion(string(script.Body), bundle); found.kind > 0 && found.version > 0 {
			knownVersions.Store(address, found)
			return found
		}
	}
	return apiVersion{}
}

// listScripts returns the addresses of Zalo's own scripts, the one that usually has the version first.
func listScripts(html string) []string {
	base, _ := url.Parse(webURL)
	var scripts []string
	for _, match := range scriptPattern.FindAllStringSubmatch(html, -1) {
		if u, err := base.Parse(match[1]); err == nil && strings.HasPrefix(u.Hostname(), "zalo-chat-static.") {
			scripts = append(scripts, u.String())
		}
	}
	slices.SortStableFunc(scripts, func(a, b string) int {
		return rank(b) - rank(a)
	})
	return scripts
}

func rank(address string) int {
	if configPattern.MatchString(address) {
		return 1
	}
	return 0
}

func parseVersion(script, bundle string) apiVersion {
	version := versionPattern.FindStringSubmatch(script)
	kind := typePattern.FindStringSubmatch(script)
	if version == nil || kind == nil {
		return apiVersion{}
	}
	text := cmp.Or(kind[3], kind[2])
	if kind[3] == "" && strings.EqualFold(bundle, "embed") {
		text = kind[1]
	}
	var found apiVersion
	found.kind, _ = strconv.Atoi(text)
	found.version, _ = strconv.Atoi(version[1])
	return found
}

const acceptPage = "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7"

// withBrowser adds the headers that Zalo Web's own requests have when it runs in a browser.
func withBrowser(header map[string]string) map[string]string {
	header["Accept-Language"] = "vi-VN,vi;q=0.9,fr-FR;q=0.8,fr;q=0.7,en-US;q=0.6,en;q=0.5"
	header["Sec-Ch-Ua"] = `"Chromium";v="130", "Google Chrome";v="130", "Not?A_Brand";v="99"`
	header["Sec-Ch-Ua-Mobile"] = "?0"
	header["Sec-Ch-Ua-Platform"] = `"Windows"`
	return header
}

// PageHeader returns the headers of the login pages on id.zalo.me. site is the value of Sec-Fetch-Site.
func PageHeader(site string) map[string]string {
	return withBrowser(map[string]string{
		"Accept":                    acceptPage,
		"Priority":                  "u=0, i",
		"Sec-Fetch-Dest":            "document",
		"Sec-Fetch-Mode":            "navigate",
		"Sec-Fetch-Site":            site,
		"Upgrade-Insecure-Requests": "1",
		"Referrer-Policy":           "strict-origin-when-cross-origin",
	})
}

// ScriptHeader returns the headers of the login requests that run in the page.
func ScriptHeader(site, referer string) map[string]string {
	return withBrowser(map[string]string{
		"Accept":          "*/*",
		"Priority":        "u=1, i",
		"Sec-Fetch-Dest":  "empty",
		"Sec-Fetch-Mode":  "cors",
		"Sec-Fetch-Site":  site,
		"Referer":         referer,
		"Referrer-Policy": "strict-origin-when-cross-origin",
	})
}
