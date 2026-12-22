package templating

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestFuncMapCasing(t *testing.T) {
	tests := []struct {
		name, input, pascal, camel, kebab, snake string
	}{
		{"accented Latin", "éclair-service", "ÉclairService", "éclairService", "éclair-service", "éclair_service"},
		{"later multibyte word", "my-éclair", "MyÉclair", "myÉclair", "my-éclair", "my_éclair"},
		{"Cyrillic", "привет-мир", "ПриветМир", "приветМир", "привет-мир", "привет_мир"},
		{"three-byte uncased", "東京-service", "東京Service", "東京Service", "東京-service", "東京_service"},
		{"four-byte uncased", "😀-service", "😀Service", "😀Service", "😀-service", "😀_service"},
		{"four-byte cased", "𐐨-service", "𐐀Service", "𐐨Service", "𐐨-service", "𐐨_service"},
		{"case conversion changes byte width", "ȿuffix-service", "ⱾuffixService", "ȿuffixService", "ȿuffix-service", "ȿuffix_service"},
		{"whole-word lower changes byte width", "KELVIN-service", "KelvinService", "kelvinService", "kelvin-service", "kelvin_service"},
		{"Unicode case boundaries", "ÉclairService", "ÉclairService", "éclairService", "éclair-service", "éclair_service"},
		{"separators", " my-service_name\tvalue ", "MyServiceNameValue", "myServiceNameValue", "my-service-name-value", "my_service_name_value"},
		{"camel input", "myService", "MyService", "myService", "my-service", "my_service"},
		{"Pascal input", "MyService", "MyService", "myService", "my-service", "my_service"},
		{"acronyms", "HTTPServerID", "HttpServerId", "httpServerId", "http-server-id", "http_server_id"},
		{"digits", "version2Service", "Version2Service", "version2Service", "version2-service", "version2_service"},
		{"empty", "", "", "", "", ""},
		{"delimiter only", "-_ \t\n", "", "", "", ""},
	}
	fm := FuncMap()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, helper := range []struct {
				name, want string
			}{
				{"pascalCase", tt.pascal},
				{"camelCase", tt.camel},
				{"kebabCase", tt.kebab},
				{"snakeCase", tt.snake},
			} {
				t.Run(helper.name, func(t *testing.T) {
					got := fm[helper.name].(func(string) string)(tt.input)
					assert.Equal(t, helper.want, got)
					assert.True(t, utf8.ValidString(got), "output must be valid UTF-8: %q", got)
				})
			}
		})
	}
}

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
