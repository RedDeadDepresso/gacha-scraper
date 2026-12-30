package scrapers

import (
	"strings"
	"testing"
)

func TestParseSilverPalace(t *testing.T) {
	src := `{"characters":[
		{"id":1002,"names":{"en":"Hugin","ja":"フギン"}},
		{"id":1501,"names":{"en":"Ashley"},"name_with_job":{"en":"Ashley: Cinderella","ja":"アシュリー・シンデレラ"}},
		{"id":1502,"names":{"en":"Gratia","zh":"库拉蒂"},"name_with_job":{"zh":"{0}·骑士"}},
		{"id":101,"names":{"en":"Munin","zh":"雾宁"}},
		{"id":1001,"names":{"en":"Munin","zh":"雾宁","zhtw":"霧寧"}}]}`
	got, err := parseSilverPalace(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[1].Name[LangEN] != "Ashley" || got[3].Name[LangEN] != "Munin" {
		t.Fatalf("unexpected order or merge: %+v", got)
	}
	if got[3].Name[LangTW] != "霧寧" {
		t.Errorf("zh_tw not merged: %+v", got[3].Name)
	}
	want := "Ashley: Cinderella|Cinderella|アシュリー・シンデレラ|シンデレラ"
	if a := strings.Join(got[1].Aliases, "|"); a != want {
		t.Errorf("aliases = %q, want %q", a, want)
	}
	if a := strings.Join(got[0].Aliases, "|"); a != "库拉蒂·骑士" {
		t.Errorf("Gratia aliases = %q", a)
	}
}
