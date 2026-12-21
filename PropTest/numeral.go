package Prop_test

import "strings"

type RomanNumerals struct {
	Value  int
	Symbol string
}

var allRomanNumerals = []RomanNumerals{
	{1000, "M"},
	{900, "CM"},
	{500, "D"},
	{400, "CD"},
	{100, "C"},
	{90, "XC"},
	{50, "L"},
	{40, "XL"},
	{10, "X"},
	{9, "IX"},
	{5, "V"},
	{4, "IV"},
	{1, "I"},
}

func ConvertToRoman(hindu int) string {
	var result strings.Builder

	for _, numeral := range allRomanNumerals {
		for hindu >= numeral.Value {
			result.WriteString(numeral.Symbol)
			hindu -= numeral.Value
		}
	}
	return result.String()
}

func IterativelyConvertToHindu(roman string) (hindu int) {
	for _, numeral := range allRomanNumerals {
		for strings.HasPrefix(roman, numeral.Symbol) {
			hindu += numeral.Value
			roman = strings.TrimPrefix(roman, numeral.Symbol)
		}
	}
	return
}

func RecursivelyConvertToHindu(roman string) (hindu int) {
	for _, numeral := range allRomanNumerals {
		if strings.HasPrefix(roman, numeral.Symbol) {
			return numeral.Value + RecursivelyConvertToHindu(strings.TrimPrefix(roman, numeral.Symbol))
		}
	}
	return
}
