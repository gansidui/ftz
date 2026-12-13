package ftz

import (
	"strings"
	"testing"
)

var benchmarkText string

func BenchmarkTraditionalToSimplified(b *testing.B) {
	const simplified = "欢迎使用语音合成服务，今天我们一起学习如何生成清晰自然的中文语音。"
	const traditional = "歡迎使用語音合成服務，今天我們一起學習如何生成清晰自然的中文語音。"
	const phrases = "為甚麼這隻貓正在吃麵包？乾隆年間天氣乾燥，衣服已經晾乾。他說著話，笑著走著，最後睡著了。"

	cases := []struct {
		name string
		text string
	}{
		{
			name: "Short",
			text: "你好，世界！",
		},
		{
			name: "ASCII",
			text: strings.Repeat("Welcome to TTS 2026. ", 48),
		},
		{
			// “20”和“02”与“看著”落在同一个短语分组。
			name: "RepeatedDigits",
			text: strings.Repeat("2020", 150),
		},
		{
			name: "Simplified",
			text: strings.Repeat(simplified, 32),
		},
		{
			name: "Traditional",
			text: strings.Repeat(traditional, 32),
		},
		{
			name: "Phrases",
			text: strings.Repeat(phrases, 24),
		},
		{
			name: "Qian",
			text: strings.Repeat("乾隆與乾坤，乾燥與乾淨。", 88),
		},
		{
			name: "Zhu",
			text: strings.Repeat("著名作家的著作，拿著書走著。", 75),
		},
		{
			name: "Mixed",
			text: strings.Repeat("TTS 2.0，這是中文。日本語・한국어🙂，带着 3 个 examples。", 32),
		},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.text)))
			for i := 0; i < b.N; i++ {
				benchmarkText = TraditionalToSimplified(tc.text)
			}
		})
	}
}
