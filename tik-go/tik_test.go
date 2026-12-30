package tik_test

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"testing"

	tik "github.com/romshark/tik/tik-go"
)

type Token struct {
	Str  string
	Type tik.TokenType
}

func ToTestTokens(input string, toks tik.Tokens) []Token {
	if len(toks) == 0 {
		return nil
	}
	t := make([]Token, len(toks))
	for i, tok := range toks {
		t[i] = Token{
			Str:  tok.String(input),
			Type: tok.Type,
		}
	}
	return t
}

func TestParse(t *testing.T) {
	t.Parallel()

	parser := tik.NewParser()
	f := func(t *testing.T, input string, expect ...Token) {
		t.Helper()
		got, err := parser.Parse(input)
		requireNoErr(t, err)
		actual := ToTestTokens(input, got.Tokens)
		requireDeepEqual(t, expect, actual)
	}

	// String literal only
	f(t, "hello world",
		Token{"hello world", tik.TokenTypeLiteral},
	)
	f(t, "  hello world  ",
		Token{"hello world", tik.TokenTypeLiteral},
	)

	// Context.
	f(t, "[c] hello world",
		Token{"[c]", tik.TokenTypeContext},
		Token{"hello world", tik.TokenTypeLiteral},
	)
	f(t, "\r\n\t [c]\t\r\n hello world\r\n\t ",
		Token{"[c]", tik.TokenTypeContext},
		Token{"hello world", tik.TokenTypeLiteral},
	)
	f(t, "[c] [b]okay",
		Token{"[c]", tik.TokenTypeContext},
		Token{"[b]okay", tik.TokenTypeLiteral},
	)

	// Integer placeholders
	f(t, "integer: {integer}",
		Token{"integer: ", tik.TokenTypeLiteral},
		Token{"{integer}", tik.TokenTypeInteger},
	)
	f(t, "  {integer} suffix  ",
		Token{"{integer}", tik.TokenTypeInteger},
		Token{" suffix", tik.TokenTypeLiteral},
	)
	f(t, "[context] {integer} suffix",
		Token{"[context]", tik.TokenTypeContext},
		Token{"{integer}", tik.TokenTypeInteger},
		Token{" suffix", tik.TokenTypeLiteral},
	)
	f(t, "  [context]  {integer} suffix  ",
		Token{"[context]", tik.TokenTypeContext},
		Token{"{integer}", tik.TokenTypeInteger},
		Token{" suffix", tik.TokenTypeLiteral},
	)

	// Number placeholders
	f(t, "{number} suffix",
		Token{"{number}", tik.TokenTypeNumber},
		Token{" suffix", tik.TokenTypeLiteral},
	)
	f(t, "  {number} suffix  ",
		Token{"{number}", tik.TokenTypeNumber},
		Token{" suffix", tik.TokenTypeLiteral},
	)
	f(t, "[context] {number} suffix",
		Token{"[context]", tik.TokenTypeContext},
		Token{"{number}", tik.TokenTypeNumber},
		Token{" suffix", tik.TokenTypeLiteral},
	)
	f(t, "  [context]  {number} suffix  ",
		Token{"[context]", tik.TokenTypeContext},
		Token{"{number}", tik.TokenTypeNumber},
		Token{" suffix", tik.TokenTypeLiteral},
	)

	// Text placeholders
	f(t, `{text} {text}, {text}{text}`,
		Token{`{text}`, tik.TokenTypeText},
		Token{" ", tik.TokenTypeLiteral},
		Token{`{text}`, tik.TokenTypeText},
		Token{", ", tik.TokenTypeLiteral},
		Token{`{text}`, tik.TokenTypeText},
		Token{`{text}`, tik.TokenTypeText},
	)

	// Text placeholders with gender
	f(t, "{name}",
		Token{"{name}", tik.TokenTypeTextWithGender},
	)
	f(t, "{name}",
		Token{"{name}", tik.TokenTypeTextWithGender},
	)
	f(t, "Welcome, {name}",
		Token{"Welcome, ", tik.TokenTypeLiteral},
		Token{"{name}", tik.TokenTypeTextWithGender},
	)

	// Pluralization.
	f(t, "You're {ordinal} out of {# contenders}",
		Token{"You're ", tik.TokenTypeLiteral},
		Token{"{ordinal}", tik.TokenTypeOrdinal},
		Token{" out of ", tik.TokenTypeLiteral},
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{" contenders", tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)
	f(t, `{# files are being copied to folder '{text}'}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{" files are being copied to folder '", tik.TokenTypeLiteral},
		Token{`{text}`, tik.TokenTypeText},
		Token{"'", tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)
	f(t, `{# messages from {text}} at {time-medium} on {date-short}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{" messages from ", tik.TokenTypeLiteral},
		Token{`{text}`, tik.TokenTypeText},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
		Token{" at ", tik.TokenTypeLiteral},
		Token{"{time-medium}", tik.TokenTypeTimeMedium},
		Token{" on ", tik.TokenTypeLiteral},
		Token{"{date-short}", tik.TokenTypeDateShort},
	)
	f(t, `{# new files in}{# folders}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{" new files in", tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{" folders", tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)

	// Blank pluralization (no content after #).
	f(t, `{#}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)
	f(t, `あなたには{#}件のメッセージがあります。`,
		Token{"あなたには", tik.TokenTypeLiteral},
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
		Token{"件のメッセージがあります。", tik.TokenTypeLiteral},
	)

	// Adjacent content (no space after #).
	f(t, `{#件のメッセージ}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{"件のメッセージ", tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)
	f(t, `{#abc}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{"abc", tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)
	f(t, `{#026}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{"026", tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)
	f(t, `{#_abc}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{"_abc", tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)

	// Date and time.
	f(t, `{date-full}{date-long}{date-medium}{date-short}
		{time-full}{time-long}{time-medium}{time-short}`,
		Token{"{date-full}", tik.TokenTypeDateFull},
		Token{"{date-long}", tik.TokenTypeDateLong},
		Token{"{date-medium}", tik.TokenTypeDateMedium},
		Token{"{date-short}", tik.TokenTypeDateShort},
		Token{"\n\t\t", tik.TokenTypeLiteral},
		Token{"{time-full}", tik.TokenTypeTimeFull},
		Token{"{time-long}", tik.TokenTypeTimeLong},
		Token{"{time-medium}", tik.TokenTypeTimeMedium},
		Token{"{time-short}", tik.TokenTypeTimeShort},
	)

	// Escape sequences.
	f(t, `\{not a placeholder\}`,
		Token{`{not a placeholder}`, tik.TokenTypeLiteral},
	)
	f(t, `\\\{not a placeholder\\\}`,
		Token{`\{not a placeholder\}`, tik.TokenTypeLiteral},
	)
	f(t, `\\text after`,
		Token{`\text after`, tik.TokenTypeLiteral},
	)
	f(t, `\ntext after\n\t\\\n`,
		Token{`\ntext after\n\t\\n`, tik.TokenTypeLiteral},
	)
	f(t, `{# \{files\}}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{` {files}`, tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)
	f(t, `{# files\\}`,
		Token{"{#", tik.TokenTypeCardinalPluralStart},
		Token{` files\`, tik.TokenTypeLiteral},
		Token{"}", tik.TokenTypeCardinalPluralEnd},
	)

	// Sequence of escaped reverse solidus.
	f(t, `before \\\\{time-medium} after`,
		Token{`before \\`, tik.TokenTypeLiteral},
		Token{`{time-medium}`, tik.TokenTypeTimeMedium},
		Token{` after`, tik.TokenTypeLiteral},
	)
}

func TestParseErr(t *testing.T) {
	t.Parallel()

	parser := tik.NewParser()

	f := func(t *testing.T, expectErr error, expectAtSuffix string, input string) {
		t.Helper()
		tk, err := parser.Parse(input)
		requireErrIs(t, expectErr, err)
		requireDeepEqual(t, tik.TIK{}, tk)
		var pErr tik.ParseError
		if errors.As(err, &pErr) {
			actualSuffix := input[pErr.Index:]
			requireEqual(t, expectAtSuffix, actualSuffix)
		}
	}

	f(t, tik.ErrTextEmpty, ``, ``)
	f(t, tik.ErrTextEmpty, `   `, `   `)
	f(t, tik.ErrTextEmpty, ``, `[context]`)
	f(t, tik.ErrTextEmpty, ``, `[context]   `)
	f(t, tik.ErrTextEmpty, "\t\r\n ", "\t\r\n ")
	f(t, tik.ErrContextNoSeparator, `Text`, `[context]Text`)
	f(t, tik.ErrContextNoSeparator, `[b]okay`, `[c][b]okay`)
	f(t, tik.ErrContextNoSeparator, `Текст`, `[контекст]Текст`)
	f(t, tik.ErrContextEmpty, `[] Text`, `[] Text`)
	f(t, tik.ErrContextEmpty, `[] Text`, "\t\t[] Text")
	f(t, tik.ErrContextEmpty, `[]`, "[]")
	f(t, tik.ErrContextEmpty, `[  ] Text`, `[  ] Text`)
	f(t, tik.ErrContextEmpty, "[\r\n\t ] Text", "[\r\n\t ] Text")
	f(t, tik.ErrContextInvalid, `[not escaped\] Text`, `[not escaped\] Text`)
	f(t, tik.ErrContextInvalid, `[{invalid}] Text`, `[{invalid}] Text`)
	f(t, tik.ErrContextInvalid, `[{] Text`, `[{] Text`)
	f(t, tik.ErrContextInvalid, `[}] Text`, `[}] Text`)
	f(t, tik.ErrContextInvalid, `[[]] Text`, `[[]] Text`)
	f(t, tik.ErrContextInvalid, `[[nope]] Text`, `[[nope]] Text`)
	f(t, tik.ErrContextInvalid, `[a[b]c] Text`, `[a[b]c] Text`)
	f(t, tik.ErrContextInvalid, `[a\[b\]c] Text`, `[a\[b\]c] Text`)
	f(t, tik.ErrContextUnclosed, `[`, "[")
	f(t, tik.ErrContextUnclosed, `[abc`, "[abc")
	f(t, tik.ErrContextUnclosed, "[\t\r\n ", "[\t\r\n ")
	f(t, tik.ErrCardinalPluralTrailingSpace, ` }`, `trailing space: {# messages }`)
	f(t, tik.ErrCardinalPluralTrailingSpace, ` }`, `trailing space: {#messages }`)
	f(t, tik.ErrCardinalPluralTrailingSpace, "\t}", "trailing tab: {# messages\t}")
	f(t, tik.ErrUnknownPlaceholder, `{April 21}`, `unknown placeholder: {April 21}`)
	f(t, tik.ErrUnknownPlaceholder, `{8/16/99}`, `unknown placeholder: {8/16/99}`)
	f(t, tik.ErrUnclosedPlaceholder, `{`, `unexpected EOF: {`)
	f(t, tik.ErrUnclosedPlaceholder, `{x`, `unexpected EOF: {x`)
	f(t, tik.ErrUnclosedPlaceholder, `{{`, `unexpected EOF: {{`)
	f(t, tik.ErrUnclosedPlaceholder, `{# files`, `unclosed plural: {# files`)
	f(t, tik.ErrUnclosedPlaceholder, `{# from {text}`, `unclosed plural: {# from {text}`)
	f(t, tik.ErrUnclosedPlaceholder, `{# from {text} to`,
		`unclosed plural: {# from {text} to`)
	f(t, tik.ErrUnclosedPlaceholder, `{# files \}`, `unclosed plural: {# files \}`)
	f(t, tik.ErrUnclosedPlaceholder, `{# in {text}`,
		`second unclosed plural: {# files} {# in {text}`)
	f(t, tik.ErrNestedPluralization, `{# folders}}`, `nested pluralization: {# messages in {# folders}}`)
	f(t, tik.ErrCardinalPluralEmpty, ` }`, `empty pluralization: {# }`)
	f(t, tik.ErrCardinalPluralEmpty, "\t}", "empty pluralization: {#\t}")
	f(t, tik.ErrCardinalPluralEmpty, `  }`, `empty pluralization: {#  }`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{date-full}}`,
		`illegal pluralization: {# {date-full}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{date-full}}`, `illegal pluralization: {# {date-full}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{date-long}}`, `illegal pluralization: {# {date-long}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{date-medium}}`, `illegal pluralization: {# {date-medium}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{date-short}}`, `illegal pluralization: {# {date-short}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{time-full}}`, `illegal pluralization: {# {time-full}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{time-long}}`, `illegal pluralization: {# {time-long}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{time-medium}}`, `illegal pluralization: {# {time-medium}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{time-short}}`, `illegal pluralization: {# {time-short}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{currency}}`, `illegal pluralization: {# {currency}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{integer}}`, `illegal pluralization: {# {integer}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{number}}`, `illegal pluralization: {# {number}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{ordinal}}`, `illegal pluralization: {# {ordinal}}`)
	// No-space variants.
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{integer}}`, `illegal: {#{integer}}`)
	f(t, tik.ErrDirectiveStartsCardinalPlural, `{currency}}`, `illegal: {#{currency}}`)
}

func TestTokenizeErrMsg(t *testing.T) {
	t.Parallel()

	parser := tik.NewParser()

	f := func(t *testing.T, input string, expectErrMsg string) {
		t.Helper()
		tk, err := parser.Parse(input)
		requireEqual(t, expectErrMsg, err.Error())
		requireDeepEqual(t, tik.TIK{}, tk)
	}

	// String literal only.
	f(t, "hello world {", "at index 12: unclosed placeholder")
	f(t, "{unknown}", "at index 0: unknown placeholder")
	f(t, "{# messages in {# folders}}", "at index 15: nested pluralization")
}

func TestTIKPlaceholdersIter(t *testing.T) {
	t.Parallel()

	p := tik.NewParser()

	tk, err := p.Parse(`[context]
		{date-full}
		{date-long}
		{date-medium}
		{date-short}
		{time-short}
		{time-medium}
		{time-long}
		{time-full}
		{currency}
		{# messages}{ordinal}`)
	requireNoErr(t, err)
	expect := []tik.Token{
		// 0 is a context.
		tk.Tokens[1],
		// 2 is a string literal.
		tk.Tokens[3],
		// 4 is a string literal.
		tk.Tokens[5],
		// 6 is a string literal.
		tk.Tokens[7],
		// 8 is a string literal.
		tk.Tokens[9],
		// 10 is a string literal.
		tk.Tokens[11],
		// 12 is a string literal.
		tk.Tokens[13],
		// 14 is a string literal.
		tk.Tokens[15],
		// 16 is a string literal.
		tk.Tokens[17],
		// 18 is a string literal.
		tk.Tokens[19],
		// 20 is a string literal.
		// 21 is a cardinal plural end.
		tk.Tokens[22],
	}

	var actual []tik.Token
	for i, tok := range tk.Placeholders() {
		requireEqual(t, i, len(actual))
		actual = append(actual, tok)
	}

	requireDeepEqual(t, expect, actual)

	// Test break
	{
		counter := 0
		for range tk.Placeholders() {
			counter++
			break
		}
		requireEqual(t, 1, counter)
	}
}

func TestTokenType_String(t *testing.T) {
	f := func(t *testing.T, expect string, value tik.TokenType) {
		t.Helper()
		requireDeepEqual(t, expect, value.String())
	}

	f(t, `unknown`, 0)
	f(t, `unknown`, 255)
	f(t, `context`, tik.TokenTypeContext)
	f(t, `literal`, tik.TokenTypeLiteral)
	f(t, `text`, tik.TokenTypeText)
	f(t, `text with gender`, tik.TokenTypeTextWithGender)
	f(t, `integer`, tik.TokenTypeInteger)
	f(t, `number`, tik.TokenTypeNumber)
	f(t, `pluralization`, tik.TokenTypeCardinalPluralStart)
	f(t, `pluralization block end`, tik.TokenTypeCardinalPluralEnd)
	f(t, `ordinal`, tik.TokenTypeOrdinal)
	f(t, `date full`, tik.TokenTypeDateFull)
	f(t, `date long`, tik.TokenTypeDateLong)
	f(t, `date medium`, tik.TokenTypeDateMedium)
	f(t, `date short`, tik.TokenTypeDateShort)
	f(t, `time full`, tik.TokenTypeTimeFull)
	f(t, `time long`, tik.TokenTypeTimeLong)
	f(t, `time medium`, tik.TokenTypeTimeMedium)
	f(t, `time short`, tik.TokenTypeTimeShort)
	f(t, `currency`, tik.TokenTypeCurrency)
}

func TestICUTranslator(t *testing.T) {
	t.Parallel()

	translator := tik.NewICUTranslator()
	p := tik.NewParser()

	f := func(t *testing.T, expect, tikInput string) {
		t.Helper()
		tk, err := p.Parse(tikInput)
		requireNoErr(t, err)
		actual := translator.TIK2ICU(tk)
		requireEqual(t, expect, actual)
	}

	f(t, "hello world", "hello world")
	f(t, "hello world", "[context] hello world")
	f(t, "hello {var0}", `hello {text}`)
	f(t, "hello {var0}", `[more context] hello {text}`)
	f(t, "Привiт, земля", "Привiт, земля")
	f(t,
		"today''s lucky number is {var0, number, integer}",
		`today's lucky number is {integer}`)
	f(t,
		"it''s {var0, number} degrees",
		`it's {number} degrees`)
	f(t,
		"your account balance: {var0, number, currency}",
		`your account balance: {currency}`)
	f(t,
		`today is {var0, date, full}`,
		"today is {date-full}")
	f(t,
		`today is {var0, date, long}`,
		"today is {date-long}")
	f(t,
		`today is {var0, date, medium}`,
		"today is {date-medium}")
	f(t,
		`today is {var0, date, short}`,
		"today is {date-short}")
	f(t,
		`current time is {var0, time, full}`,
		"current time is {time-full}")
	f(t,
		`current time is {var0, time, long}`,
		"current time is {time-long}")
	f(t,
		`current time is {var0, time, medium}`,
		"current time is {time-medium}")
	f(t,
		`current time is {var0, time, short}`,
		"current time is {time-short}")
	f(t,
		"You''re {var0, ordinal}",
		`You're {ordinal}`)
	f(t,
		"hello {var0} and {var1}",
		`hello {text} and {text}`)
	f(t,
		"{var0_gender, select, other {{var0}}} received the message",
		`{name} received the message`)
	f(t,
		"{var0} from {var1_gender, select, other {{var1}}} "+
			"to {var2_gender, select, other {{var2}}}",
		`{text} from {name} to {name}`)
	f(t,
		"{var0, plural, other "+
			"{# messages from {var1_gender, select, other {{var1}}} '#'new}}",
		`{# messages from {name} #new}`)
	f(t,
		"it''s {var0, date, long}, {var1, time, short}",
		`it's {date-long}, {time-short}`)
	f(t,
		"You have {var0, plural, other {# messages}}",
		`You have {# messages}`)
	f(t,
		"You have {var0, plural, other {# messages}} "+
			"in {var1, plural, other {# folders}}.",
		`You have {# messages} in {# folders}.`)

	// Blank pluralization.
	f(t,
		"{var0, plural, other {#}}",
		`{#}`)
	f(t,
		"{var0, plural, other {#}}{var1, plural, other {#}}",
		`{#}{#}`)
	f(t,
		"あなたには{var0, plural, other {#}}件のメッセージがあります。",
		`あなたには{#}件のメッセージがあります。`)

	// Context
	f(t, `Message`, `[context] Message`)
	// Context
	f(t, `Текст сообщения.`, `[текст контекста] Текст сообщения.`)

	// Escaped braces are quoted, a run of them in one quoted section.
	f(t, `Use '{'curly'}' braces`, `Use \{curly\} braces`)
	f(t, `Close with '}'`, `Close with \}`)
	f(t, `'{{'double'}}'`, `\{\{double\}\}`)
	f(t, `'{'{var0}'}'`, `\{{text}\}`)
	f(t, `'''{'quoted'}'''`, `'\{quoted\}'`)
	f(t, `back\slash '{'`, `back\\slash \{`)
	f(t, `{var0, plural, other {# '{'files'}'}}`, `{# \{files\}}`)

	// # is quoted only in a plural, where it stands for the number.
	f(t, `Use # here`, `Use # here`)
	f(t, `{var0, plural, other {# issues tagged '#'bug}}`, `{# issues tagged #bug}`)
	f(t, `{var0, plural, other {# '#{'tags'}'}}`, `{# #\{tags\}}`)
}

func FuzzTokenize(f *testing.F) {
	f.Add("")
	f.Add(`hello world`)
	f.Add(`integer: {integer}`)
	f.Add(`\n`)
	f.Add(`\{not a placeholder}\{again, not a placeholder}`)
	f.Add(`\\text after`)
	f.Add(`\\\\text after`)
	f.Add("You're {4th} out of {# contenders}")
	f.Add("{unknown}")
	f.Add(`
		{text}
		{name}
		{integer}
		{ordinal}
		{# something}
		{number}
		{currency}
		{date-full}
		{date-long}
		{date-medium}
		{date-short}
		{time-full}
		{time-long}
		{time-medium}
		{time-short}
	`)

	f.Fuzz(func(t *testing.T, input string) {
		parser := tik.NewParser()
		tk, err := parser.Parse(input)
		// If an error occurs, ensure it's one of the expected error types.
		if err != nil {
			_ = err.Error()
			return
		}
		for range tk.Placeholders() {
			// Just iterate to ensure it doesn't panic.
		}
	})
}

func BenchmarkParseFnPlaceholdersOnly(b *testing.B) {
	parser := tik.NewParser()
	for b.Loop() {
		err := parser.ParseFn(`{date-full}{date-long}{date-medium}{date-short}`+
			`{time-short}{time-medium}{time-long}{time-full}`+
			`{integer}{number}{text}{name}{currency}{ordinal}`,
			func(_ tik.TIK) {})
		if err.Err != nil {
			panic(err)
		}
	}
}

func BenchmarkParseFnFewPlaceholders(b *testing.B) {
	parser := tik.NewParser()

	loremIpsum, err := os.ReadFile("testdata/lorem_ipsum_fewplaceholders.txt")
	requireNoErr(b, err)
	input := string(loremIpsum)

	for b.Loop() {
		err := parser.ParseFn(input, func(_ tik.TIK) {})
		if err.Err != nil {
			panic(err)
		}
	}
}

func BenchmarkParseFnNoPlaceholders(b *testing.B) {
	parser := tik.NewParser()

	loremIpsum, err := os.ReadFile("testdata/lorem_ipsum.txt")
	requireNoErr(b, err)
	input := string(loremIpsum)

	for b.Loop() {
		err := parser.ParseFn(input, func(_ tik.TIK) {})
		if err.Err != nil {
			panic(err)
		}
	}
}

func BenchmarkParseFnNoPlaceholdersShort(b *testing.B) {
	parser := tik.NewParser()

	input := string("Short key")

	for b.Loop() {
		err := parser.ParseFn(input, func(_ tik.TIK) {})
		if err.Err != nil {
			panic(err)
		}
	}
}

func BenchmarkTIK2ICUBuf(b *testing.B) {
	parser := tik.NewParser()
	translator := tik.NewICUTranslator()

	input := string("On {date-long} you had " +
		"{# messages at {time-long}} in {# main folders}")
	tk, err := parser.Parse(input)
	requireNoErr(b, err)

	for b.Loop() {
		translator.TIK2ICUBuf(tk, func(buf *bytes.Buffer) {
			_ = buf // Simulate doing something with the buffer.
		})
	}
}

func requireDeepEqual[T any](tb testing.TB, expect, actual T) {
	tb.Helper()
	if !reflect.DeepEqual(expect, actual) {
		tb.Fatalf("\nexpected: %#v;\nreceived: %#v", expect, actual)
	}
}

func requireEqual[T comparable](tb testing.TB, expect, actual T) {
	tb.Helper()
	if expect != actual {
		tb.Fatalf("\nexpected: %#v;\nreceived: %#v", expect, actual)
	}
}

func requireErrIs(tb testing.TB, expect, actual error) {
	tb.Helper()
	if !errors.Is(actual, expect) {
		var msg string
		if actual != nil {
			msg = actual.Error()
		}
		tb.Fatalf("\nexpected: %#v;\nreceived: %#v (%s)", expect, actual, msg)
	}
}

func requireNoErr(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatalf("\nexpected: no error;\nreceived: %#v", err)
	}
}
