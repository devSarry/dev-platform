package shellwords

import (
	"errors"
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []string
	}{
		{name: "plain", line: "python manage.py migrate", want: []string{"python", "manage.py", "migrate"}},
		{name: "collapses whitespace", line: "  python\tmanage.py   migrate\n", want: []string{"python", "manage.py", "migrate"}},
		{name: "single quotes keep spaces", line: "echo 'hello world'", want: []string{"echo", "hello world"}},
		{name: "empty argument", line: `echo ""`, want: []string{"echo", ""}},
		{name: "empty single quoted argument", line: "echo ''", want: []string{"echo", ""}},
		{name: "double quotes keep spaces", line: `echo "hello world"`, want: []string{"echo", "hello world"}},
		{name: "double quotes join text", line: `echo "hello "world`, want: []string{"echo", "hello world"}},
		{name: "single quotes are literal", line: `echo 'a\nb'`, want: []string{"echo", `a\nb`}},
		{name: "double quote escapes", line: `echo "a\"b\\c\$d"`, want: []string{"echo", `a"b\c$d`}},
		{name: "double quote keeps unknown escape", line: `echo "a\nb"`, want: []string{"echo", `a\nb`}},
		{name: "backslash outside quotes", line: `echo hello\ world`, want: []string{"echo", "hello world"}},
		{name: "escaped quote", line: `echo \"quoted\"`, want: []string{"echo", `"quoted"`}},
		{name: "quoted flag", line: `python manage.py report --format '{"rows": 2}'`, want: []string{"python", "manage.py", "report", "--format", `{"rows": 2}`}},
		{name: "only whitespace", line: "   ", want: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse(test.line)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("Parse(%q) = %#v, want %#v", test.line, got, test.want)
			}
		})
	}
}

func TestParseRejectsUnbalancedInput(t *testing.T) {
	for name, line := range map[string]string{
		"unterminated single quote": "echo 'hello",
		"unterminated double quote": `echo "hello`,
		"trailing backslash":        `echo hello\`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(line)
			if !errors.Is(err, ErrUnterminatedQuote) && !errors.Is(err, ErrTrailingEscape) {
				t.Fatalf("Parse(%q) error = %v", line, err)
			}
		})
	}
}
