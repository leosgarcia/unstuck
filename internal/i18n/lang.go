package i18n

import (
	"embed"
	"encoding/json"
	"github.com/jeandeaual/go-locale"
	"strings"
)

//go:embed locales/*.json
var files embed.FS
var Codes = []string{"en", "pt-BR", "es", "ru", "zh-CN", "it", "fr"}

type Text map[string]string

func Detect() string {
	s, _ := locale.GetLocale()
	tag, _, _ := strings.Cut(strings.ReplaceAll(s, "_", "-"), ".")
	base, _, _ := strings.Cut(tag, "-")
	for _, code := range Codes {
		if strings.EqualFold(base, strings.Split(code, "-")[0]) {
			return code
		}
	}
	return "en"
}
func Load(code string) Text {
	b, err := files.ReadFile("locales/" + code + ".json")
	if err != nil {
		if code != "en" {
			return Load("en")
		}
		panic(err)
	}
	var t Text
	if err = json.Unmarshal(b, &t); err != nil {
		panic(err)
	}
	return t
}
