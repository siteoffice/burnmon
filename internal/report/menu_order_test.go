package report

import (
	"regexp"
	"strings"
	"testing"
)

// The side menu of BurnMon keeps this order.
func TestMenuOrder(t *testing.T) {
	out, err := Render([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range regexp.MustCompile(`page\('([a-z]+)','`).FindAllStringSubmatch(out, -1) {
		got = append(got, m[1])
	}
	want := "street,now,history,sessions,tools,last,about"
	if strings.Join(got, ",") != want {
		t.Errorf("menu: %s, want %s", strings.Join(got, ","), want)
	}
}
