package jsvm

import (
	"encoding/json"
	"testing"

	"github.com/dop251/goja"
	"github.com/dop251/goja/parser"
)

// Accepted 2.3.0 behavior is verified against unmodified upstream source as
// well as both patched assets. Historical 2.2.2 fixture observations stay intact.
func TestJSONata230AcceptedUpstreamChanges(t *testing.T) {
	for name, source := range map[string]string{
		"official":  resourceOfficialJSONata,
		"canonical": library,
		"embedded":  runtimeLibrary,
	} {
		t.Run(name, func(t *testing.T) {
			vm := goja.New()
			vm.SetParserOptions(parser.WithDisableSourceMaps)
			if _, err := vm.RunString(source); err != nil {
				t.Fatal(err)
			}
			for _, tc := range []struct {
				name, expression, document, expected string
			}{
				{"grouping", "$sum(items{category: $sum(price)}.*)", `{"items":[{"category":"a","price":2},{"category":"a","price":3},{"category":"b","price":7}]}`, "12"},
				{"regex iteration", "$replace('aba',/a/,function($m){$exists($m.next())?'more':'last'})", `{}`, `"moreblast"`},
				{"padding cap", "$pad('x',10000002,'0')", `{}`, `{"error":"D2016"}`},
			} {
				t.Run(tc.name, func(t *testing.T) {
					expression, _ := json.Marshal(tc.expression)
					script := `(async function(){try{return JSON.stringify(await jsonata(` + string(expression) + `).evaluate(` + tc.document + `));}catch(e){return JSON.stringify({error:e.code});}})()`
					value, err := vm.RunString(script)
					if err != nil {
						t.Fatal(err)
					}
					promise, ok := value.Export().(*goja.Promise)
					if !ok || promise.State() != goja.PromiseStateFulfilled || promise.Result().String() != tc.expected {
						t.Fatalf("upstream result differs: %v", value)
					}
				})
			}
		})
	}
}
