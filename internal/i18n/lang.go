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
	for _, code := range Codes {
		if strings.EqualFold(strings.Split(strings.ReplaceAll(strings.Split(s, ".")[0], "_", "-"), "-")[0], code[:2]) {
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
