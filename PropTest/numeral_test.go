package Prop_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

var cases = []struct {
	Hindu int
	Roman string
}{
	{Hindu: 1, Roman: "I"},
	{Hindu: 2, Roman: "II"},
	{Hindu: 3, Roman: "III"},
	{Hindu: 4, Roman: "IV"},
	{Hindu: 5, Roman: "V"},
	{Hindu: 6, Roman: "VI"},
	{Hindu: 7, Roman: "VII"},
	{Hindu: 8, Roman: "VIII"},
	{Hindu: 9, Roman: "IX"},
	{Hindu: 10, Roman: "X"},
	{Hindu: 14, Roman: "XIV"},
	{Hindu: 18, Roman: "XVIII"},
	{Hindu: 20, Roman: "XX"},
	{Hindu: 39, Roman: "XXXIX"},
	{Hindu: 40, Roman: "XL"},
	{Hindu: 47, Roman: "XLVII"},
	{Hindu: 49, Roman: "XLIX"},
	{Hindu: 50, Roman: "L"},
	{Hindu: 57, Roman: "LVII"},
	{Hindu: 59, Roman: "LIX"},
	{Hindu: 90, Roman: "XC"},
	{Hindu: 100, Roman: "C"},
	{Hindu: 400, Roman: "CD"},
	{Hindu: 500, Roman: "D"},
	{Hindu: 900, Roman: "CM"},
	{Hindu: 1000, Roman: "M"},
	{Hindu: 1984, Roman: "MCMLXXXIV"},
	{Hindu: 3999, Roman: "MMMCMXCIX"},
	{Hindu: 2014, Roman: "MMXIV"},
	{Hindu: 1006, Roman: "MVI"},
	{Hindu: 798, Roman: "DCCXCVIII"},
}

func TestRomanNumerals(t *testing.T) {

	for _, test := range cases {
		t.Run(fmt.Sprintf("%d gets converted to %q", test.Hindu, test.Roman), func(t *testing.T) {
			got := ConvertToRoman(test.Hindu)

			if got != test.Roman {
				t.Errorf("got %q, want %q", got, test.Roman)
			}
		})
	}

}

func TestConvertingToHindu(t *testing.T) {
	for _, test := range cases {
		t.Run(fmt.Sprintf("%q gets converted to %d", test.Roman, test.Hindu), func(t *testing.T) {
			got := IterativelyConvertToHindu(test.Roman)

			if got != test.Hindu {
				t.Errorf("got %d, want %d", got, test.Hindu)
			}
		})

	}
}

func TestPropertiesOfConversion(t *testing.T) {
	t.Run("Taking the result of ConvertToRoman(N) and passing it to ConvertToHindu should return us N",
		func(t *testing.T) {
			assertion := func(hindu uint16) bool {
				roman := ConvertToRoman(int(hindu))
				fromRoman := IterativelyConvertToHindu(roman)
				return fromRoman == int(hindu)
			}

			QuickCheckMethods(t, assertion)
		},
	)

	t.Run("No more than 3 consecutive identical characters in the generated Roman numeral",
		func(t *testing.T) {
			assertion := func(hindu uint16) bool {
				roman := ConvertToRoman(int(hindu))
				return CheckConsecutive(t, roman)
			}

			QuickCheckMethods(t, assertion)
		},
	)

	t.Run("Valid Subtractors (I, X, C)", func(t *testing.T) {

		assertion := func(hindu uint16) bool {
			roman := ConvertToRoman(int(hindu))
			return HasValidSubtractors(t, roman)
		}

		QuickCheckMethods(t, assertion)
	})

	t.Run("Only I, X and C can be subtractors", func(t *testing.T) {
		assertion := func(hindu uint16) bool {
			roman := ConvertToRoman(int(hindu))
			return HasValidSubtractors(t, roman)
		}

		QuickCheckMethods(t, assertion)
	})

}

func HasValidSubtractors(t testing.TB, roman string) bool {
	t.Helper()

	runes := []rune(roman)

	for i := 0; i+1 < len(runes); i++ {
		currVal, okCurr := symbolValue(runes[i])
		nextVal, okNext := symbolValue(runes[i+1])

		if !okCurr || !okNext {
			return false
		}

		if currVal < nextVal {
			switch runes[i] {
			case 'I', 'X', 'C':

			default:
				return false
			}
		}
	}
	return true
}

func symbolValue(r rune) (int, bool) {
	switch r {
	case 'I':
		return 1, true
	case 'V':
		return 5, true
	case 'X':
		return 10, true
	case 'L':
		return 50, true
	case 'C':
		return 100, true
	case 'D':
		return 500, true
	case 'M':
		return 1000, true
	default:
		return 0, false
	}
}

func CheckConsecutive(t testing.TB, roman string) bool {
	t.Helper()
	var prev rune
	streak := 0

	for _, r := range roman {
		if r == prev {
			streak++
			if streak > 3 {
				return false
			}
		} else {
			prev = r
			streak = 1
		}
	}
	return true
}

func QuickCheckMethods(t testing.TB, assertion func(hindu uint16) bool) (err error) {
	t.Helper()

	config := quick.Config{
		MaxCount: 1000,
		Values: func(v []reflect.Value, r *rand.Rand) {
			v[0] = reflect.ValueOf(uint16(r.Intn(4000)))
		},
	}

	err = quick.Check(assertion, &config)

	if err != nil {
		t.Error("failed checks", err)
	}

	return
}

func BenchmarkConvertToHinduRecursive(b *testing.B) {
	for b.Loop() {
		RecursivelyConvertToHindu("MCMLXXXIV")
	}
}

func BenchmarkConvertToHinduIterative(b *testing.B) {
	for b.Loop() {
		IterativelyConvertToHindu("MCMLXXXIV")
	}
}
