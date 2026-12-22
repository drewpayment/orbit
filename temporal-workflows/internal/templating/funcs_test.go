package templating

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

func TestFuncMap(t *testing.T) {
	fm := FuncMap()

	call := func(t *testing.T, name string, args ...interface{}) interface{} {
		t.Helper()
		fn, ok := fm[name]
		if !ok {
			t.Fatalf("FuncMap missing %q", name)
		}
		switch f := fn.(type) {
		case func(string) string:
			return f(args[0].(string))
		case func(string, string) string:
			return f(args[0].(string), args[1].(string))
		case func(string, string, string) string:
			return f(args[0].(string), args[1].(string), args[2].(string))
		case func(string, string) bool:
			return f(args[0].(string), args[1].(string))
		case func(int, string) string:
			return f(args[0].(int), args[1].(string))
		case func([]string, string) string:
			return f(args[0].([]string), args[1].(string))
		case func(string, string) []string:
			return f(args[0].(string), args[1].(string))
		case func(interface{}) (string, error):
			s, err := f(args[0])
			if err != nil {
				t.Fatal(err)
			}
			return s
		default:
			t.Fatalf("unsupported func signature for %q: %T", name, fn)
			return nil
		}
	}

	assert.Equal(t, "orders", call(t, "lower", "ORDERS"))
	assert.Equal(t, "ORDERS", call(t, "upper", "orders"))
	assert.Equal(t, "Orders Service", call(t, "title", "orders service"))
	assert.Equal(t, "orders", call(t, "trim", "  orders  "))
	assert.Equal(t, "orders", call(t, "trimPrefix", "my-orders", "my-"))
	assert.Equal(t, "orders", call(t, "trimSuffix", "orders-svc", "-svc"))
	assert.Equal(t, "orders-new", call(t, "replace", "orders-old", "old", "new"))
	assert.Equal(t, "fallback", call(t, "default", "", "fallback"))
	assert.Equal(t, "value", call(t, "default", "value", "fallback"))
	assert.Equal(t, `"orders"`, call(t, "quote", "orders"))
	assert.Equal(t, "my-service", call(t, "kebabCase", "MyService"))
	assert.Equal(t, "my_service", call(t, "snakeCase", "MyService"))
	assert.Equal(t, "MyService", call(t, "pascalCase", "my-service"))
	assert.Equal(t, "myService", call(t, "camelCase", "my-service"))
	assert.Equal(t, true, call(t, "contains", "orders-service", "service"))
	assert.Equal(t, true, call(t, "hasPrefix", "orders-service", "orders"))
	assert.Equal(t, true, call(t, "hasSuffix", "orders-service", "service"))
	assert.Equal(t, "a,b,c", call(t, "join", []string{"a", "b", "c"}, ","))
	assert.Equal(t, []string{"a", "b", "c"}, call(t, "split", "a,b,c", ","))
	assert.Equal(t, "  orders", call(t, "indent", 2, "orders"))
	assert.Equal(t, "\n  orders", call(t, "nindent", 2, "orders"))

	jsonOut := call(t, "toJson", map[string]string{"key": "value"})
	assert.JSONEq(t, `{"key":"value"}`, jsonOut.(string))
}

func TestQuoteRoundTrip(t *testing.T) {
	quote := FuncMap()["quote"].(func(string) string)
	cases := []struct {
		name, value, want string
	}{
		{"plain", "orders", `"orders"`},
		{"quotes", `say "hi"`, `"say \"hi\""`},
		{"backslashes", `path\name\`, `"path\\name\\"`},
		{"newline and tab", "line\n\tend", `"line\n\tend"`},
		{"empty", "", `""`},
		{"HTML", "<>&", `"<>&"`},
		{"non-ASCII", "café 日本語 😀", `"café 日本語 😀"`},
		{"carriage return", "a\rb", `"a\rb"`},
		{"controls", "\x00\x01\b\f\x1f", `"\u0000\u0001\b\f\u001f"`},
		{"YAML controls", "\u007f\u0080\u0084\u0086\u009f", `"\u007f\u0080\u0084\u0086\u009f"`},
		{"next line", "a\u0085b", `"a\u0085b"`},
		{"line separators", "a\u2028b\u2029c", `"a\u2028b\u2029c"`},
		{"YAML forbidden", "\ufffe\uffff", `"\ufffe\uffff"`},
		{"printable boundaries", "~\u00a0\ufffd", `"~ �"`},
		{"trailing whitespace", " value \n\t", `" value \n\t"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := quote(tc.value)
			assert.Equal(t, tc.want, got)
			for _, format := range []struct {
				name, content, want string
				decode              func([]byte, interface{}) error
			}{
				{"JSON", `{"description": {{ .v | quote }}}`, `{"description": ` + tc.want + `}`, json.Unmarshal},
				{"YAML", `description: {{ .v | quote }}`, `description: ` + tc.want, yaml.Unmarshal},
			} {
				t.Run(format.name, func(t *testing.T) {
					var scalar string
					if assert.NoError(t, format.decode([]byte(got), &scalar)) {
						assert.Equal(t, tc.value, scalar)
					}
					rendered, err := Render(format.content, map[string]string{"v": tc.value})
					if !assert.NoError(t, err) {
						return
					}
					assert.Equal(t, format.want, rendered)
					var document map[string]string
					if assert.NoError(t, format.decode([]byte(rendered), &document)) {
						assert.Equal(t, map[string]string{"description": tc.value}, document)
					}
				})
			}
		})
	}
}

// Exercise every C0/C1 code point, not only representative range endpoints.
func TestQuoteAllControlCharacters(t *testing.T) {
	quote := FuncMap()["quote"].(func(string) string)
	for r := rune(0); r <= 0x9f; r++ {
		if r >= 0x20 && r < 0x7f {
			continue
		}
		t.Run(fmt.Sprintf("U+%04X", r), func(t *testing.T) {
			escape := fmt.Sprintf(`\u%04x`, r)
			switch r {
			case '\b':
				escape = `\b`
			case '\t':
				escape = `\t`
			case '\n':
				escape = `\n`
			case '\f':
				escape = `\f`
			case '\r':
				escape = `\r`
			}
			value := " café <>&日本語 " + string(r) + " \\n\t\n"
			want := `" café <>&日本語 ` + escape + ` \\n\t\n"`
			assert.Equal(t, want, quote(value))
			for _, format := range []struct {
				name, template string
				decode         func([]byte, interface{}) error
			}{
				{"JSON", `{"description": {{ .v | quote }}}`, json.Unmarshal},
				{"YAML", `description: {{ .v | quote }}`, yaml.Unmarshal},
			} {
				t.Run(format.name, func(t *testing.T) {
					out, err := Render(format.template, map[string]string{"v": value})
					if !assert.NoError(t, err) {
						return
					}
					var document map[string]string
					if assert.NoError(t, format.decode([]byte(out), &document)) {
						assert.Equal(t, map[string]string{"description": value}, document)
					}
				})
			}
		})
	}
}

func TestQuoteCompatibilityAndErrors(t *testing.T) {
	assert.Equal(t, `"orders"`, FuncMap()["quote"].(func(string) string)("orders"))
	// quote's readable HTML must not change the separate toJson helper.
	toJSON := FuncMap()["toJson"].(func(interface{}) (string, error))
	got, err := toJSON("<>&")
	assert.NoError(t, err)
	assert.Equal(t, `"\u003c\u003e\u0026"`, got)
	_, err = toJSON(make(chan int))
	assert.Error(t, err)
	for _, content := range []string{`{{ .missing | quote }}`, `{{ quote 42 }}`} {
		out, err := Render(content, map[string]string{})
		assert.Error(t, err)
		assert.Empty(t, out)
	}
}
