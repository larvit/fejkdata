package fewrows

import "testing"

func TestOfLowersEachEntrysRepeatToTheMost(t *testing.T) {
	for name, c := range map[string]struct{ template, want string }{
		"a repeat over the most": {
			`{"dataset":{"a":{"columns":{"id":"1"},"repeat":1001},"b":{"columns":{"id":"1"},"per":"a","repeat":2e9}},"output":"sql"}`,
			`{"dataset":{"a":{"columns":{"id":"1"},"repeat":1000},"b":{"columns":{"id":"1"},"per":"a","repeat":1000}},"output":"sql"}`,
		},
		"a repeat at the most":             {`{ "dataset": {"a":{"repeat":1000}} }`, `{ "dataset": {"a":{"repeat":1000}} }`},
		"a repeat that is no whole number": {`{ "dataset": {"a":{"repeat":1001.5}} }`, `{ "dataset": {"a":{"repeat":1001.5}} }`},
		"a repeat past what a run counts":  {`{ "dataset": {"a":{"repeat":9007199254740992}} }`, `{ "dataset": {"a":{"repeat":9007199254740992}} }`},
		"the highest repeat a run counts":  {`{"dataset":{"a":{"repeat":9007199254740991}}}`, `{"dataset":{"a":{"repeat":1000}}}`},
		"no repeat":                        {`{ "dataset": {"a":{"columns":{}}} }`, `{ "dataset": {"a":{"columns":{}}} }`},
		"a repeat that is no number":       {`{ "dataset": {"a":{"repeat":"2000"}} }`, `{ "dataset": {"a":{"repeat":"2000"}} }`},
		"an entry that is no object":       {`{ "dataset": {"a":"{/b}"} }`, `{ "dataset": {"a":"{/b}"} }`},
		"a dataset that is no object":      {`{ "dataset": 2000 }`, `{ "dataset": 2000 }`},
		"no dataset":                       {`{ "columns": {}, "repeat": 2000 }`, `{ "columns": {}, "repeat": 2000 }`},
		"no object":                        {`{/b}`, `{/b}`},
		"a key written twice": {
			`{"dataset":{"a":{"repeat":2000,"columns":{"c":"1","c":"2"}}}}`,
			`{"dataset":{"a":{"repeat":2000,"columns":{"c":"1","c":"2"}}}}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Of(c.template, 1000); got != c.want {
				t.Errorf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}
