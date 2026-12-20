package i18n

import "testing"

func TestSetAndT(t *testing.T) {
	Set("id")
	if T("halo", "hello") != "halo" || !Indonesian() {
		t.Fatal("id")
	}
	Set("en")
	if T("halo", "hello") != "hello" || Indonesian() {
		t.Fatal("en")
	}
	t.Setenv("LC_ALL", "id_ID.UTF-8")
	Set("auto")
	if !Indonesian() {
		t.Fatal("auto id")
	}
	t.Setenv("LC_ALL", "en_US.UTF-8")
	Set("auto")
	if Indonesian() {
		t.Fatal("auto en")
	}
}

func TestFromArgs(t *testing.T) {
	cases := map[string][]string{
		"id":   {"-addr", "x", "-lang", "id"},
		"en":   {"--lang=en"},
		"auto": {"-debug"},
	}
	for want, args := range cases {
		if got := FromArgs(args); got != want {
			t.Fatalf("%v: got %q want %q", args, got, want)
		}
	}
}
