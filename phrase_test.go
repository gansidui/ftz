package ftz

import (
	"strings"
	"testing"
)

func TestT2SPhrasePriority(t *testing.T) {
	// "一" 与 "伀" 的码点低八位相同，仍需区分完整词语。
	pairs := []string{
		"一二", "甲",
		"一二三", "乙",
		"伀二", "丙",
		"甲三", "丁",
	}
	groups := groupPhrases(pairs...)
	reference := strings.NewReplacer(pairs...)
	for _, input := range []string{"一二三", "伀二", "伀三", "一二伀二", "甲三", "🙂一二三"} {
		got := groups.replace(input)
		if want := reference.Replace(input); got != want {
			t.Errorf("replace(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestT2SUnicode(t *testing.T) {
	cases := map[string]string{
		"":               "",
		"🙂𠮷繁體中文":         "🙂𠮷繁体中文",
		"𠮷看著書，原著🙂":       "𠮷看着书，原著🙂",
		"簡體\xff\xe4\xb8": "简体���",
		"\xff乾燥":         "�干燥",
		"�著名\u0000":      "�著名\u0000",
	}
	for input, want := range cases {
		if got := TraditionalToSimplified(input); got != want {
			t.Errorf("TraditionalToSimplified(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPhraseGroupsASCIIStart(t *testing.T) {
	pairs := []string{
		"看著書", "看着书",
		"看著", "看着",
		"拿著書", "拿着书",
		"第1", "第一",
	}
	extended := append(pairs, "20", "二十", "a字", "甲字")
	inputs := []string{"2020看著書", "a字看著", "20拿著書", "看著20a字", "11++看著書", "第1次"}

	for _, rules := range [][]string{pairs, extended} {
		groups := groupPhrases(rules...)
		reference := strings.NewReplacer(rules...)
		for _, input := range inputs {
			got := groups.replace(input)
			if want := reference.Replace(input); got != want {
				t.Errorf("replace(%q) = %q, want %q", input, got, want)
			}
		}
	}
}
