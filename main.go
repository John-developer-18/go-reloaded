package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	//This section is to get the argument from the command line
	args := os.Args[1]

	data, err := os.ReadFile(args)

	if err != nil {
		panic(err)
	}

	text := strings.Fields(string(data))

	for i := 0; i < len(text); i++ {

		c := text[i]

		//the cap case
		if c == "(cap)" {
			text[i-1] = strings.Title(text[i-1])
			text = slices.Delete(text, i, i+1)
		}

		//the low case
		if c == "(low)" {
			text[i-1] = strings.ToLower(text[i-1])
			text = slices.Delete(text, i, i+1)
		}

		//the up case
		if text[i] == "(up)" {
			text[i-1] = strings.ToUpper(text[i-1])
			text = slices.Delete(text, i, i+1)
			i--
		}

		if text[i] == "(cap," {
			num := getNum(text[i+1])

			for a := i; a > i-num; a-- {
				text[a-1] = strings.Title(text[a-1])
			}
			text = slices.Delete(text, i, i+2)

			i--
		}

		if c == "(low," {
			num := getNum(text[i+1])

			for a := i; a > i-num; a-- {
				text[a-1] = strings.ToLower(text[a-1])
			}
			text = slices.Delete(text, i, i+2)
		}

		if c == "(up," {
			num := getNum(text[i+1])

			for a := i; a > i-num; a-- {
				text[a-1] = strings.ToLower(text[a-1])
			}
			text = slices.Delete(text, i, i+2)
		}

		if punc([]rune(text[i])[0]) {
			if isWordPunc([]rune(text[i])) {
				text[i-1] += text[i]
				text = slices.Delete(text, i, i+1)
				i--
			}
		}

		if text[i] == "a" && isLetterVowel([]rune(text[i+1])[0]) {
			text[i] = "an"
		}

		if text[i] == "an" && !isLetterVowel([]rune(text[i+1])[0]) {
			text[i] = "a"
		}

		if text[i] == "(hex)" && isHex(text[i-1]) {
			text[i-1] = hex(text[i-1])
			text = slices.Delete(text, i, i+1)
			i--
		}

		if text[i] == "(bin)" && isHex(text[i-1]) {
			text[i-1] = bin(text[i-1])
			text = slices.Delete(text, i, i+1)
			i--
		}

	}

	// for i, r := range text {
	// 	fmt.Println(i, r)
	// }

	fmt.Println(text)
	fmt.Println(strings.Join(text, " "))

}

func getNum(s string) int {
	r := []rune(s)
	var e int
	if r[len(r)-1] == ')' {
		e, _ = strconv.Atoi(string(r[0 : len(r)-1]))
	}
	return e
}

func punc(r rune) bool {

	switch r {
	case '.', ',', '!', '?', ':', ';':
		return true
	default:
		return false
	}
}

func isWordPunc(sr []rune) bool {

	for _, c := range sr {
		if !punc(c) {
			return false
		}
	}
	return true
}

func isLetterVowel(r rune) bool {
	switch r {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	}
	return false
}

func isHex(word string) bool {
	w := strings.ToUpper(word)
	for _, c := range w {
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func isBin(word string) bool {
	w := strings.ToUpper(word)
	for _, c := range w {
		if !(c == 0 || c == 1) {
			return false
		}
	}
	return true
}

func bin(word string) string {
	s := []rune(word)
	var s2 []int

	for _, c := range s {
		num, _ := strconv.Atoi(string(c))
		s2 = append(s2, num)
	}
	b := 1
	d := 0
	for i := len(s2) - 1; i >= 0; i-- {
		c := s2[i] * b
		d += c
		b *= 2
	}
	return strconv.Itoa(d)
}

func hex(word string) string {
	s := []rune(word)
	var s2 []int

	for _, c := range s {
		switch c {
		case 'A':
			s2 = append(s2, 10)
		case 'B':
			s2 = append(s2, 11)
		case 'C':
			s2 = append(s2, 12)
		case 'D':
			s2 = append(s2, 13)
		case 'E':
			s2 = append(s2, 14)
		case 'F':
			s2 = append(s2, 15)
		default:
			num, _ := strconv.Atoi(string(c))
			s2 = append(s2, num)
		}
	}
	b := 1
	d := 0
	for i := len(s2) - 1; i >= 0; i-- {
		c := s2[i] * b
		d += c
		b *= 16
	}
	return strconv.Itoa(d)
}
