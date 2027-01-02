package measurements

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	astra = "{family:`gpt-6-3-astra`,name:`GPT-6.3 Astra`,labName:`OpenAI`,released:`2026-12-11`,open:!1,effortLabel:`max`," +
		"intelligence:64,tokens:44632,tokensTotal:64867983,cost:.5,costTotal:5799,time:null,inputPrice:8,outputPrice:40,context:1e6," +
		"code:{intelligence:55,tokens:1,tokensTotal:2,cost:null,costTotal:null,time:3}}"
	pending = "{family:`soon`,name:`Soon`,intelligence:null,code:null}"
)

// script looks like the real one: the data is somewhere inside, and a helper stands between the tables.
func script(rows ...string) []byte {
	return []byte("import{a as b}from'./x.js';function f(e){let t={};return e?{...t,[e]:1}:t}" +
		"var q={fetchedAt:`2026-12-12T23:32:40.347Z`,sources:[],sourceHash:\"" + strings.Repeat("a", 64) + "\",models:[" +
		strings.Join(rows, ",") + "]},w={\"gpt-6-3-astra\":{tier:`Large`,color:`light-dark(#000, #fff)`}}," +
		"e=Object.keys(w).filter(e=>w[e]),r={'kimi-k3':{color:`red`}},z=1;export{q as default};")
}

func TestParseBundle(t *testing.T) {
	bundle, err := parseBundle(script(astra, pending))

	require.NoError(t, err)
	require.Equal(t, "2026-12-12T23:32:40.347Z", bundle.FetchedAt.Format("2006-01-02T15:04:05.000Z"))
	require.Equal(t, strings.Repeat("a", 64), bundle.SourceHash)
	require.Equal(t, map[string]entities.Tier{"gpt-6-3-astra": entities.TierLarge}, bundle.Tiers)
	require.Equal(t, map[string]bool{"kimi-k3": true}, bundle.Notable)
	require.Equal(t, []Row{{
		Family:      "gpt-6-3-astra",
		Name:        "GPT-6.3 Astra",
		Lab:         "OpenAI",
		Released:    "2026-12-11",
		Effort:      "max",
		Context:     new(1e6),
		InputPrice:  new(8.0),
		OutputPrice: new(40.0),
		General: Metrics{
			Score: new(64.0), Tokens: new(44632.0), TotalTokens: new(64867983.0), Cost: new(0.5), TotalCost: new(5799.0),
		},
		Code: &Metrics{Score: new(55.0), Tokens: new(1.0), TotalTokens: new(2.0), Seconds: new(3.0)},
	}}, bundle.Rows)
}

func TestParseBundle_ReadsTexts(t *testing.T) {
	for literal, text := range map[string]string{
		`"a\xA0b"`:                 "a\u00a0b",
		`"it\'s"`:                  "it's",
		"`it\\'s`":                 "it's",
		`'say \"hi\" or "hi"'`:     `say "hi" or "hi"`,
		"`\\u{e9} \\u00e9`":        "é é",
		`"\uD83D\uDE00 \u{1F600}"`: "😀 😀",
		"`\\`\\${a} $ \\\\n`":      "`${a} $ \\n",
		"`a\r\nb\\\nc`":            "a\nbc",
		`"a\tb\0c"`:                "a\tb\x00c",
	} {
		bundle, err := parseBundle(script(strings.Replace(astra, "`GPT-6.3 Astra`", literal, 1)))
		require.NoError(t, err, literal)
		require.Equal(t, text, bundle.Rows[0].Name, literal)
	}

	bundle, err := parseBundle(script(strings.Replace(astra, "64867983", "0xe8d4a51000", 1)))
	require.NoError(t, err)
	require.InDelta(t, 1e12, *bundle.Rows[0].General.TotalTokens, 0)
}

func TestParseBundle_RefusesCode(t *testing.T) {
	for _, value := range []string{"f()", "`x${f()}`", "{[key]:true}", "{get value(){return 1}}", "{...w}", "name", "[,1]", "-1", "{a:1,a:1}", `"\\1"`, `"\\u{110000}"`, "f`x`"} {
		_, err := parseBundle(script(strings.Replace(astra, "!1", value, 1)))
		require.Error(t, err, value)
	}
}

func TestParseBundle_RefusesChangedFormat(t *testing.T) {
	for _, change := range [][2]string{
		{"intelligence:64", "intelligence:150"},
		{"intelligence:64", "intelligence:`64`"},
		{"intelligence:64,", ""},
		{"inputPrice:8", "inputPrice:-8"},
		{"inputPrice:8,", ""},
		{"cost:.5,", ""},
		{"tokens:44632", "tokens:0"},
		{"context:1e6", "context:0"},
		{"open:!1,", ""},
		{"2026-12-11", "2026-13-11"},
		{"family:`gpt-6-3-astra`", "family:`../admin`"},
		{"name:`GPT-6.3 Astra`", "name:` `"},
		{"intelligence:55", "intelligence:-5"},
		{"tier:`Large`", "tier:`Huge`"},
		{"2026-12-12T23:32:40.347Z", "yesterday"},
		{"aaaa", "zzzz"},
	} {
		changed := strings.Replace(string(script(astra)), change[0], change[1], 1)
		_, err := parseBundle([]byte(changed))
		require.Error(t, err, change)
	}

	_, err := parseBundle([]byte("var a={fetchedAt:`2026-12-12T23:32:40.347Z`},b={}"))
	require.ErrorContains(t, err, "no tables")

	_, err = parseBundle(script())
	require.Error(t, err)
}

func TestGet(t *testing.T) {
	const good = `<script type="module" crossorigin src="/assets/index-a_b.js"></script>`

	for name, test := range map[string]struct {
		page   string
		status int
		err    string
	}{
		"success":           {page: good, status: http.StatusOK},
		"script of others":  {page: `<script src="https://example.org/assets/index-a.js"></script>`, status: http.StatusOK, err: "no script"},
		"page is not ready": {page: good, status: http.StatusServiceUnavailable, err: "status 503"},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/assets/index-a_b.js" {
					_, _ = w.Write(script(astra))

					return
				}

				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.page))
			}))
			t.Cleanup(server.Close)

			bundle, err := New(server.URL).Get(t.Context())
			if test.err != "" {
				require.ErrorContains(t, err, test.err)

				return
			}

			require.NoError(t, err)
			require.Len(t, bundle.Rows, 1)
		})
	}
}
