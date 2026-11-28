package browser

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestParseTags(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		raw  string
		want []string
	}{
		{`hyperpop "drum and bass" electronic`, []string{"hyperpop", "drum and bass", "electronic"}},
		{"\t\n", []string{}},
		{"\"русский рок\"\tpop\nambient", []string{"русский рок", "pop", "ambient"}},
	} {
		if got := parseTags(test.raw); !reflect.DeepEqual(got, test.want) {
			t.Errorf("parseTags(%q)=%v, want %v", test.raw, got, test.want)
		}
	}
}

func TestSourceID(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		urn, raw, want string
	}{
		{"soundcloud:tracks:42", "42", "soundcloud:tracks:42"},
		{"", "42", "42"}, {"", `"42"`, "42"}, {"", "null", ""}, {"", "", ""},
	} {
		if got := sourceID(test.urn, json.RawMessage(test.raw)); got != test.want {
			t.Errorf("sourceID=%q, want %q", got, test.want)
		}
	}
}
