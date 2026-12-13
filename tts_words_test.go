package ftz

import "testing"

func TestTraditionalToSimplifiedTTSWords(t *testing.T) {
	cases := map[string]string{
		"他手裡拿著名片。":      "他手里拿着名片。",
		"他穿著名牌外套，背著書包。": "他穿着名牌外套，背着书包。",
		"他抱著書包走進教室。":    "他抱着书包走进教室。",
		"他背著书包，她抱著书包。":  "他背着书包，她抱着书包。",

		// “对著名单位”等句子里的“著名”不能拆开。
		"看著名作家的著作，唱著名歌曲。":     "看著名作家的著作，唱著名歌曲。",
		"看著名單曲的介紹，對著名單曲作出評論。": "看著名单曲的介绍，对著名单曲作出评论。",
		"對著名單位的評價應該客觀。":       "对著名单位的评价应该客观。",
		"看著名單口相聲演員的表演。":       "看著名单口相声演员的表演。",
		"對著名单機遊戲的評測。":         "对著名单机游戏的评测。",

		"屋子打掃得乾乾淨淨，衣服洗得乾乾净净。": "屋子打扫得干干净净，衣服洗得干干净净。",
		"旱季過後，這條小河已經乾涸。":      "旱季过后，这条小河已经干涸。",
		"餅乾、葡萄乾、魚乾、乾酪、乾麵。":    "饼干、葡萄干、鱼干、干酪、干面。",
		"饼乾和鱼乾。":      "饼干和鱼干。",
		"乾隆、乾坤、天乾地支。": "乾隆、乾坤、天干地支。",

		"註冊、聯繫方式、交通標誌。": "注册、联系方式、交通标志。",
		"註册、联繫方式、交通标誌。": "注册、联系方式、交通标志。",
	}

	for input, want := range cases {
		if got := TraditionalToSimplified(input); got != want {
			t.Errorf("TraditionalToSimplified(%q) = %q, want %q", input, got, want)
		}
		if got := TraditionalToSimplified(want); got != want {
			t.Errorf("TraditionalToSimplified(%q) = %q, want unchanged", want, got)
		}
		if ContainsTraditional(want) {
			t.Errorf("ContainsTraditional(%q) = true, want false", want)
		}
	}
}
