package tsx_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo-tsx/pkg/nsgopkg"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// text is an app's text in three languages.
var text = tsx.Translations{
	"en":      {"hello": "Hello", "greet": "Hello, %{name}!", "only.en": "English"},
	"zh":      {"hello": "你好"},
	"zh-Hant": {"hello": "妳好"},
}

// withText starts an app of source whose text is the catalogs by language.
func withText(t *testing.T, source string, catalogs tsx.Translations, opts ...nsgotest.Option) *nsgotest.App {
	t.Helper()
	t.Cleanup(func() { i18n.SetApp(nil) })
	fsys := fstest.MapFS{"App.tsx": {Data: []byte(source)}}
	return nsgotest.Start(t, tsx.WithTranslations(compiler.App(fsys, "App.tsx"), catalogs), opts...)
}

// TestTranslationsFollowTheLanguage checks that the app shows a key in the
// language of its text that suits its locale, and that setLocale and
// addTranslations change what it shows.
func TestTranslationsFollowTheLanguage(t *testing.T) {
	app := withText(t, `import { mount, Text, View } from "nsgo";
import { addTranslations, availableLocales, language, setLocale, t } from "nsgo/i18n";
function shown() {
	return [t("hello"), t("greet", { name: "Jason" }), t("only.en"), t("missing", { locale: "fr" }), language(), availableLocales().join(",")].join(" | ");
}
mount(() => <View>
	<Text testID="out">{shown()}</Text>
	<Text testID="en" onPress={() => setLocale("en")}>en</Text>
	<Text testID="more" onPress={() => addTranslations({ en: { hello: "Hi" }, fr: { hello: "Bonjour" } })}>more</Text>
</View>);`, text, nsgotest.Environment(core.Environment{Locale: "zh-Hant-TW"}))
	if got, want := app.Find("id:out").Text, "妳好 | Hello, Jason! | English | fr.missing | zh-Hant | en,zh,zh-Hant"; got != want {
		t.Fatalf("in zh-Hant-TW: %q, want %q", got, want)
	}
	app.Press("id:en")
	if got, want := app.Find("id:out").Text, "Hello | Hello, Jason! | English | fr.missing | en | en,zh,zh-Hant"; got != want {
		t.Errorf("after setLocale: %q, want %q", got, want)
	}
	app.Press("id:more")
	if got, want := app.Find("id:out").Text, "Hi | Hello, Jason! | English | fr.missing | en | en,fr,zh,zh-Hant"; got != want {
		t.Errorf("after addTranslations: %q, want %q", got, want)
	}
}

// TestAddTranslationsFollowsTheLanguage checks that language() reacts on its
// own when addTranslations adds a language that suits the locale, without
// needing t() in the same reactive read.
func TestAddTranslationsFollowsTheLanguage(t *testing.T) {
	app := withText(t, `import { mount, Text, View } from "nsgo";
import { addTranslations, language, t } from "nsgo/i18n";
mount(() => <View>
	<Text testID="lang">{language()}</Text>
	<Text testID="out">{t("hello")}</Text>
	<Text testID="de" onPress={() => addTranslations({ de: { hello: "Hallo" } })}>de</Text>
</View>);`, tsx.Translations{"en": {"hello": "Hello"}, "fr": {"hello": "Bonjour"}},
		nsgotest.Environment(core.Environment{Locale: "de-DE"}))
	if got, want := app.Find("id:lang").Text, "en"; got != want {
		t.Fatalf("language before addTranslations: %q, want %q", got, want)
	}
	if got, want := app.Find("id:out").Text, "Hello"; got != want {
		t.Fatalf("text before addTranslations: %q, want %q", got, want)
	}
	app.Press("id:de")
	if got, want := app.Find("id:lang").Text, "de"; got != want {
		t.Errorf("language after addTranslations: %q, want %q", got, want)
	}
	if got, want := app.Find("id:out").Text, "Hallo"; got != want {
		t.Errorf("text after addTranslations: %q, want %q", got, want)
	}
}

// TestTranslationsEdgeCasesAndPrototypeSafety checks prototype-key safety,
// invalid addTranslations inputs, underscore locale normalization, and
// non-string interpolation values.
func TestTranslationsEdgeCasesAndPrototypeSafety(t *testing.T) {
	app := withText(t, `import { mount, Text, View } from "nsgo";
import { addTranslations, availableLocales, t } from "nsgo/i18n";
const inherited = Object.create({ name: "leaked" });
mount(() => <View>
	<Text testID="proto">{[
		t("toString"),
		t("constructor"),
		t("__proto__"),
		t("greet", inherited),
		t("greet", { name: 0 }),
		t("protoArg", { toString: "safe", constructor: "ok" }),
		t("zhKey", { locale: "zh_CN" }),
		availableLocales().join(","),
	].join(" | ")}</Text>
	<Text testID="bad" onPress={() => {
		addTranslations(null as any);
		addTranslations({ "": { hello: "bad" }, badNull: null as any, badStr: "nope" as any, pt_BR: { hi: "Oi" } });
	}}>bad</Text>
</View>);`, tsx.Translations{
		"en":    {"greet": "Hello, %{name}!", "protoArg": "%{toString}-%{constructor}"},
		"zh_CN": {"zhKey": "你好"},
	}, nsgotest.Environment(core.Environment{Locale: "en-US"}))
	if got, want := app.Find("id:proto").Text, "en.toString | en.constructor | en.__proto__ | Hello, %{name}! | Hello, 0! | safe-ok | 你好 | en,zh-CN"; got != want {
		t.Fatalf("initial: %q, want %q", got, want)
	}
	app.Press("id:bad")
	if got, want := app.Find("id:proto").Text, "en.toString | en.constructor | en.__proto__ | Hello, %{name}! | Hello, 0! | safe-ok | 你好 | en,pt-BR,zh-CN"; got != want {
		t.Errorf("after bad addTranslations: %q, want %q", got, want)
	}
}

// TestTranslationsSandboxGating checks that nsgo/i18n is withheld from
// sandboxes by default unless Sandbox.Modules names it.
func TestTranslationsSandboxGating(t *testing.T) {
	const src = `import { mount, Text } from "nsgo";
import { t } from "nsgo/i18n";
mount(() => <Text testID="out">{t("hello")}</Text>);`
	p := verified(t, src, nsgopkg.Capabilities{})
	var caught string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Catch{
			Try: func(cx *core.Scope) core.Node {
				return tsx.View{Package: p, WebUnisolated: true}.Render(cx)
			},
			Fallback: func(_ *core.Scope, err error, _ func()) core.Node {
				caught = strings.TrimSpace(err.Error())
				return core.Text{Content: "caught"}
			},
		}
	})
	app.Find("text:caught")
	if !strings.Contains(caught, `module "nsgo/i18n" is not given to this sandbox`) {
		t.Fatalf("unexpected sandbox error: %q", caught)
	}
}

// TestAnAppWithoutText checks that an app without catalogs shows a key as
// <language>.<key>, as rust-i18n does, and has no language to list.
func TestAnAppWithoutText(t *testing.T) {
	app := run(t, `import { mount, Text } from "nsgo";
import { availableLocales, language, t } from "nsgo/i18n";
mount(() => <Text testID="out">{[language(), t("hello"), availableLocales().join(",")].join(" | ")}</Text>);`)
	if got, want := app.Find("id:out").Text, "en | en.hello | "; got != want {
		t.Errorf("an app without text shows %q, want %q", got, want)
	}
}

// TestTheTextIsDeclared checks that nsgo/i18n's declaration ships with the
// types.
func TestTheTextIsDeclared(t *testing.T) {
	decl := tsx.Declarations()["types/nsgo/i18n.d.ts"]
	for _, want := range []string{"export declare function t(key: string, options?: TranslateOptions): string;", "export declare function setLocale(locale: string | null): void;", "export declare function language(): string;"} {
		if !strings.Contains(decl, want) {
			t.Errorf("nsgo/i18n's declaration lacks %q:\n%s", want, decl)
		}
	}
}
