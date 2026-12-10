//go:build embed

package web

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/text/language"
)

//go:embed home_shell.html
var homeShellSource string

var homeShell = template.Must(template.New("home").Parse(homeShellSource))

var homeMessages = map[string]struct {
	Heading, Accent, Description, Login, Register, Docs string
}{
	"en": {
		Heading: "Connect models.", Accent: "Control usage.",
		Description: "Access models available through YuYiAPI, manage keys and quotas by project, and review request history.",
		Login:       "Login", Register: "Sign up", Docs: "View Documentation",
	},
	"zh": {
		Heading: "多模型轻松接，", Accent: "用量心中有数。",
		Description: "通过羽翼接入平台提供的模型，按项目管理密钥和额度，随时查看调用记录。",
		Login:       "登录", Register: "注册", Docs: "查看文档",
	},
}

func homeLocale(request *http.Request) string {
	if cookie, err := request.Cookie("sub2api_locale"); err == nil {
		if _, ok := homeMessages[cookie.Value]; ok {
			return cookie.Value
		}
	}
	tags, _, err := language.ParseAcceptLanguage(request.Header.Get("Accept-Language"))
	if err == nil && len(tags) > 0 {
		base, _ := tags[0].Base()
		if base.String() == "zh" {
			return "zh"
		}
	}
	return "en"
}

func renderHomePages(index, settingsJSON []byte) map[string]indexPage {
	const app = `<div id="app"></div>`
	var cfg struct {
		SiteName            string `json:"site_name"`
		SiteSubtitle        string `json:"site_subtitle"`
		DocURL              string `json:"doc_url"`
		HomeContent         string `json:"home_content"`
		RegistrationEnabled bool   `json:"registration_enabled"`
		CompactHomeEnabled  bool   `json:"compact_home_enabled"`
		BackendModeEnabled  bool   `json:"backend_mode_enabled"`
		BYOKOnly            bool   `json:"byok_only"`
	}
	if bytes.Equal(settingsJSON, []byte("null")) || json.Unmarshal(settingsJSON, &cfg) != nil ||
		cfg.BackendModeEnabled || cfg.BYOKOnly || strings.TrimSpace(cfg.HomeContent) != "" ||
		!bytes.Contains(index, []byte(app)) {
		return nil
	}

	name := cfg.SiteName
	if name == "" {
		name = "YuYiAPI"
	}
	docURL := "/legal/api-quickstart"
	if candidate, err := url.Parse(strings.TrimSpace(cfg.DocURL)); err == nil &&
		(candidate.Scheme == "http" || candidate.Scheme == "https") && candidate.Hostname() != "" {
		docURL = candidate.String()
	}

	pages := make(map[string]indexPage, len(homeMessages))
	for locale, message := range homeMessages {
		description := strings.TrimSpace(cfg.SiteSubtitle)
		if description == "" || description == "Subscription to API Conversion Platform" {
			description = message.Description
		}
		var markup bytes.Buffer
		err := homeShell.Execute(&markup, struct {
			Name, Heading, Accent, Description, Login, Register, Docs, DocURL string
			Nonce                                                             string
			ShowRegistration, Compact                                         bool
		}{
			Name: name, Heading: message.Heading, Accent: message.Accent, Description: description,
			Login: message.Login, Register: message.Register, Docs: message.Docs, DocURL: docURL,
			Nonce: NonceHTMLPlaceholder, ShowRegistration: cfg.RegistrationEnabled, Compact: cfg.CompactHomeEnabled,
		})
		if err != nil {
			continue
		}
		content := bytes.Replace(index, []byte(app), []byte(`<div id="app">`+markup.String()+`</div>`), 1)
		content = bytes.Replace(content, []byte(`<html lang="zh-CN">`), []byte(`<html lang="`+locale+`">`), 1)
		pages[locale] = newIndexPage(content)
	}
	return pages
}
