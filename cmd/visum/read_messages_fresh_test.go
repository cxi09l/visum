package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/human-in-command/visum/internal/core"
	"github.com/human-in-command/visum/internal/store"
)

func TestMessageShowFreshNotice(t *testing.T) {
	for lang, notice := range map[string]string{
		core.LangEnglish: "The source differs from the stored message. See the fresh block below.\n",
		core.LangFrench:  "Le message à la source diffère de la copie enregistrée. Voir le bloc fresh ci-dessous.\n",
	} {
		native := nativeRead{rt: runtimeConfig{tr: mustCmdTranslator(t, lang), lang: lang, loc: time.UTC}}
		same := messageFreshValue(core.SourceMessage{Body: "one two"}, "one two", native)
		flat := messageFreshValue(core.SourceMessage{Body: "one\ntwo"}, "one two", native)
		different := messageFreshValue(core.SourceMessage{Body: "three"}, "one two", native)
		for _, tc := range []struct {
			name   string
			fresh  *core.Value
			json   bool
			prefix string
		}{
			{"stored", nil, false, ""},
			{"same", &same, false, ""},
			{"flattened", &flat, false, ""},
			{"changed", &different, false, notice},
			{"json", &different, true, ""},
		} {
			t.Run(lang+"/"+tc.name, func(t *testing.T) {
				var out, diag, base, baseDiag bytes.Buffer
				var result store.MessageShowResult
				var notes store.MessageNotes
				warnings := []string{"warning"}
				data := messageShowValue(result, notes, tc.fresh, native)
				if succeed(native, "message show", data, warnings, tc.json, &base, &baseDiag) != exitOK {
					t.Fatal("baseline failed")
				}
				if writeMessageShow(native, "message show", result, notes, tc.fresh, warnings, tc.json, &out, &diag) != exitOK {
					t.Fatal("message show failed")
				}
				if out.String() != tc.prefix+base.String() || diag.String() != baseDiag.String() {
					t.Errorf("expected prefix %q and otherwise unchanged output, got %.120q", tc.prefix, out.String())
				}
			})
		}
	}
}

func TestFreshComparesTheWholeStoredBody(t *testing.T) {
	native := nativeRead{rt: runtimeConfig{tr: mustCmdTranslator(t, core.LangEnglish), lang: core.LangEnglish, loc: time.UTC}}
	whole := "our answer\n\nOn Mon, 1 Jan 2027 at 10:00, someone wrote:\n> the quoted text"
	result := store.MessageShowResult{BodyText: "our answer", WholeBodyText: whole}
	if got := freshStoredBody(result); got != whole {
		t.Fatalf("compared body = %q, want the whole stored body", got)
	}
	same := messageFreshValue(core.SourceMessage{Body: whole}, freshStoredBody(result), native)
	if messageFreshDiffers(&same) {
		t.Error("an unchanged mail with a quote is reported as different")
	}
	cut := messageFreshValue(core.SourceMessage{Body: whole}, result.BodyText, native)
	if !messageFreshDiffers(&cut) {
		t.Error("the shortened body still hides the difference")
	}
	changed := messageFreshValue(core.SourceMessage{Body: whole + "\nand one more line"}, freshStoredBody(result), native)
	if !messageFreshDiffers(&changed) {
		t.Error("a mail whose text changed is reported as identical")
	}
}
