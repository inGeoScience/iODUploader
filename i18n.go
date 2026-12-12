package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed i18n/*.toml
var translations embed.FS

var bundle *i18n.Bundle

func init() {
	bundle = i18n.NewBundle(language.SimplifiedChinese)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	for _, name := range []string{"en.toml", "zh-CN.toml"} {
		data, err := translations.ReadFile("i18n/" + name)
		if err != nil {
			log.Panic(err)
		}
		if _, err := bundle.ParseMessageFileBytes(data, name); err != nil {
			log.Panic(err)
		}
	}

	executable, err := os.Executable()
	if err != nil {
		log.Panic(err)
	}
	dir := filepath.Dir(executable)
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Panic(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".toml" {
			bundle.LoadMessageFile(filepath.Join(dir, entry.Name()))
		}
	}
}

type Loc struct {
	localize *i18n.Localizer
}

func (loc *Loc) init(locLanguage string) {
	loc.localize = i18n.NewLocalizer(bundle, locLanguage)
}

func (loc *Loc) print(tag string) string {
	return loc.localize.MustLocalize(&i18n.LocalizeConfig{MessageID: tag})
}
