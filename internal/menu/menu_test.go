package menu

import (
	"slices"
	"strings"
	"testing"
)

const valid = `{
  "courses": [
    {"class": 4, "name": "Client error", "saying": "Ne može.", "translation": "Can't be done."},
    {"class": 2, "name": "Success", "saying": "Izvolite.", "translation": "Here you are."}
  ],
  "items": [
    {"code": 404, "title": "Not Found", "dish": {"name": "Prazan tanjir", "about": "An empty plate."},
     "note": "Nema.", "photo": {"author": "A", "license": "CC0", "source": "https://example.org/404"}},
    {"code": 200, "title": "OK", "dish": {"name": "Burek", "about": "A pie."},
     "note": "Fine.", "photo": {"author": "B", "license": "CC0", "source": "https://example.org/200"}},
    {"code": 204, "title": "No Content", "dish": {"name": "Soc", "about": "Grounds."},
     "note": "Empty.", "photo": {"author": "C", "license": "CC0", "source": "https://example.org/204"}}
  ]
}`

func parse(t *testing.T, doc string) *Menu {
	t.Helper()
	m, err := Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return m
}

func TestParseSortsItemsByCode(t *testing.T) {
	m := parse(t, valid)

	var codes []int
	for _, it := range m.Items() {
		codes = append(codes, it.Code)
	}
	if got, want := codes, []int{200, 204, 404}; !slices.Equal(got, want) {
		t.Errorf("codes = %v, want %v", got, want)
	}
}

func TestFind(t *testing.T) {
	m := parse(t, valid)

	if it, ok := m.Find(404); !ok || it.Dish.Name != "Prazan tanjir" {
		t.Errorf("Find(404) = %+v, %v", it, ok)
	}
	if _, ok := m.Find(500); ok {
		t.Error("Find(500) found a dish that is not on the menu")
	}
}

func TestNeighboursWrapAround(t *testing.T) {
	m := parse(t, valid)

	tests := []struct{ code, prev, next int }{
		{200, 404, 204},
		{204, 200, 404},
		{404, 204, 200},
	}
	for _, tt := range tests {
		prev, next, ok := m.Neighbours(tt.code)
		if !ok || prev.Code != tt.prev || next.Code != tt.next {
			t.Errorf("Neighbours(%d) = %d, %d, %v; want %d, %d", tt.code, prev.Code, next.Code, ok, tt.prev, tt.next)
		}
	}
	if _, _, ok := m.Neighbours(500); ok {
		t.Error("Neighbours(500) reported an unknown code as found")
	}
}

func TestSectionsGroupByClass(t *testing.T) {
	sections := parse(t, valid).Sections()

	if len(sections) != 2 {
		t.Fatalf("got %d sections, want 2", len(sections))
	}
	if sections[0].Course.Label() != "2xx" || len(sections[0].Items) != 2 {
		t.Errorf("first section = %s with %d items, want 2xx with 2", sections[0].Course.Label(), len(sections[0].Items))
	}
	if sections[1].Course.Label() != "4xx" || len(sections[1].Items) != 1 {
		t.Errorf("second section = %s with %d items, want 4xx with 1", sections[1].Course.Label(), len(sections[1].Items))
	}
}

func TestParseRejectsBrokenMenus(t *testing.T) {
	item := func(code, extra string) string {
		return `{"code": ` + code + `, "title": "T", "dish": {"name": "D", "about": "A"}, "note": "N",
			"photo": {"author": "P", "license": "CC0", "source": "S"}` + extra + `}`
	}
	course := `{"class": 2, "name": "Success", "saying": "S", "translation": "T"}`

	tests := map[string]string{
		"not json":       `nope`,
		"no items":       `{"courses": [` + course + `], "items": []}`,
		"duplicate code": `{"courses": [` + course + `], "items": [` + item("200", "") + `,` + item("200", "") + `]}`,
		"two digit code": `{"courses": [` + course + `], "items": [` + item("20", "") + `]}`,
		"no course":      `{"courses": [` + course + `], "items": [` + item("500", "") + `]}`,
		"unknown field":  `{"courses": [` + course + `], "items": [` + item("200", `, "price": 5`) + `]}`,
		"missing credit": `{"courses": [` + course + `], "items": [{"code": 200, "title": "T",
			"dish": {"name": "D", "about": "A"}, "note": "N", "photo": {}}]}`,
		"missing note": `{"courses": [` + course + `], "items": [{"code": 200, "title": "T",
			"dish": {"name": "D", "about": "A"}, "photo": {"author": "P", "license": "CC0", "source": "S"}}]}`,
	}
	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(strings.NewReader(doc)); err == nil {
				t.Error("Parse accepted a broken menu")
			}
		})
	}
}
