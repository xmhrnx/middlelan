package localize

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// tr translates s and fills its {placeholders} from name, value pairs.
func T(s string, args ...any) string {
	return giode.Intl(s, args...)
}

// trn translates s, a message with plural forms, for count n; {count}
// in the message is n. English plural forms live in locales/en.json.
func PluralText(s string, n int, args ...any) string {
	return giode.Intl(s, append([]any{"count", n}, args...)...)
}

// msg marks English text in tables (navigation, tool catalog) that is
// translated with tr where it's shown.
func Msg(s string) string { return s }

// weekdays are the short day names, Sunday first.
var weekdays = [...]string{Msg("Sun"), Msg("Mon"), Msg("Tue"), Msg("Wed"), Msg("Thu"), Msg("Fri"), Msg("Sat")}

// WeekdayShort is t's day of the week, abbreviated, in the language.
func WeekdayShort(t time.Time) string { return T(weekdays[t.Weekday()]) }

// arrowForward joins "from → to" pairs, pointing the reading direction.
func ArrowForward() string {
	if i18n.RTL() {
		return " ← "
	}
	return " → "
}

// chevronBack and chevronForward name the chevron icons pointing back
// and forward in the reading direction.
func ChevronBack() string {
	if i18n.RTL() {
		return "chevron-right"
	}
	return "chevron-left"
}

func ChevronForward() string {
	if i18n.RTL() {
		return "chevron-left"
	}
	return "chevron-right"
}

// placeName translates the geo package's placeholder for an address it
// couldn't locate; real places pass through.
func PlaceName(p string) string {
	if p == "Location unknown" {
		return T("Location unknown")
	}
	return p
}

// ltr keeps a number and its unit ("25.8 Kbps") in that order inside
// right-to-left text: a left-to-right mark before the number binds it
// to the unit. Left to right, s is returned as it is.
func ltr(s string) string {
	if i18n.RTL() {
		return "\u200e" + s
	}
	return s
}

// Widgets built once keep the label they were given. localized runs a
// function that labels them now and again every time the language
// changes; syncLocale, called every frame, notices the change.
var (
	localeHooks []func()
	localeSeen  uint64
)

func Localized(fn func()) {
	fn()
	localeHooks = append(localeHooks, fn)
}

func SyncLocale() {
	v := i18n.Version()
	if v == localeSeen {
		return
	}
	localeSeen = v
	for _, fn := range localeHooks {
		fn()
	}
}

// ApplyLanguage switches the interface language and redraws it; ""
// returns to the system's language.
func ApplyLanguage(code string) {
	if code == "" {
		code = i18n.SystemLocale()
	}
	giode.SetLocale(code)
}
