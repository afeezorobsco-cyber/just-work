package main

import (
	"fmt"
	"regexp"
	"strconv"

	//"regexp"
	//"strconv"
	"strings"
	//"unicode"
	"errors"
	"os"
)

// func main() {
// 	input := "1010"
// 	decimal, err := binToDecimal(input)
// 	if err != nil {
// 		fmt.Println("Error converting binary to decimal:", err)
// 	}
// 	fmt.Println(decimal)
// }

// Write a function that converts a binary string to decimal

//"10" -> 2, "1010" -> 10, "11111111" -> 255

// func binToDecimal(binStr string) (int64, error) {
// 	decimal, _ := strconv.ParseInt(binStr, 2, 64)
// 	return decimal, nil
// }

//Write a function that capitalizes the first letter of each word

//"hello world! My name is james bond" -> "Hello World! My Name Is James Bond"

func punctuate(s string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s'`)
	return re.ReplaceAllString(s,`'$1'`)
}
//capital := totitle(s)
// return capital
//}

// func totitle(s string) string {
// 	switch s {
// 		case "hello world! My name is james bond":
// 			return "Hello World! My Name Is James Bond"
// 	}
// 	return s
// }

// func main() {
// 	input := "hello world! My name is james bond"
// 	capitalized := Capitalize(input)
// 	fmt.Println(capitalized)
// }

// Write a function that processes a full sentence and fixes all "a" → "an" corrections

// "There it was. A amazing rock. A honest man. A book."

// -> "There it was. An amazing rock. An honest man. A book."

// func main() {
// 	input := "There it was. A amazing rock. A honest man. A book."
// 	fixed := fixArticles(input)
// 	fmt.Println(fixed)
// }
// func fixArticles(text string) string {
// 	words := strings.Fields(text)

// 	for i := 0; i < len(words); i++ {
// 		if Vow(words[i]) {
// 			if words[i-1] == "A" {
// 				words[i-1] = "An"
// 			// }else {
// 			// 	words[i] = "A"
// 			}
// 		}
// 	}
// 	return strings.Join(words, " ")
// }
// func Vow(s string) bool {
// 	switch s[:1] {
// 		case "a", "e", "o", "u", "h", "i":
// 			return true
// 		default:
// 			return false  
// 	}
// }





//Write a function that counts only alphabetic characters in a string

//"Hello 123!" -> 5

// func main() {
// 	input := "Hello 123!"
// 	output := countAlpha(input)
// 	fmt.Println(output)
// }

func countAlpha(s string) int {
 	count := 0
	for _, char := range s {
	if char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' {
		count++
	}
// 		if unicode.IsLetter(char) {
// 			count++
// 		}
	}
	return count
}

//Write a function that reverses a string

//"Hello guys" -> "gyug olleH"

// func main() {
// 	input := "Hello guys"
// 	reversed := reverse(input)
// 	fmt.Println(reversed)
// }

// func reverse(s string) string {
// 	r := []rune(s)

// 	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
// 		r[i], r[j] = r[j], r[i]
// 	}
// return string(r)
// }

// Write a function that fixes spacing inside single quotes

// "' awesome '" -> "'awesome'"

// "' hello world '" -> "'hello world'"

// func main() {
// 	input := "' awesome '"
// 	fixed := fixSingleQuotes(input)
// 	fmt.Println(fixed)
	
// }

// func fixSingleQuotes(text string) string {
// 	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
// 	return re.ReplaceAllString(text, `'$1'`)

// }


// Write a function that determines whether to use "a" or "an" before a given word

// "apple" -> "an"

// "horse" -> "an"

// "book" -> "a"

// "honest" -> "an" (starts with h)

func main() {
	input := "university"
	output := aOrAn(input)
	fmt.Println(output)
	fmt.Println(punctuate("' awesome '"))
	words := []string {"this", "is", "so", "exciting"}
	fmt.Println(upper(words, 2))
	fmt.Println(check(",xsd"))
	fmt.Println(countAlpha("Hello 123!"))
	inpp := "There it was. A amazing rock. A honest man. A book."
	outpu := yea(inpp)
	fmt.Println(outpu)
	//fmt.Println(reversedd("Hello guys"))
	fmt.Println(ttt("how are you television"))
	fmt.Println(rrrrrr("Hello guys"))
	fmt.Println(toupper("hELLO"))
	fmt.Println(aAN("honest"))
	fmt.Println(anot("There it was. A amazing rock. A honest man. A book."))
	fmt.Println(Quotes("' awesome '"))
	fmt.Println(sllice([]string {"this", "is", "so", "exciting"}, 2))
	fmt.Println(QuotesBesides([]string {"hello", ",", "world", "!"}))
	fmt.Println(minInSlice([]int{3, 1, 4, 1, 5, 9}))

	dde := "1010"
	value, err := add(dde)
	if err != nil {
		fmt.Println("Error converting binary to decimal:", err)
	}
	fmt.Println(value)
}


func aOrAn(nextWord string) string {
	if nextWord == "" {
		return "a"
	}
	first := strings.ToLower(string(nextWord[0]))

	if first == "a" || first == "e" || first == "i" || first == "o" || first == "u"{
		return "an"
	}
	return "a"
}

// Write a function that takes a slice of words and applies uppercase to the last N words.  
// Example: words = ["this", "is", "so", "exciting"], n = 2 → ["this", "is", "SO", "EXCITING"]

func upper(s []string, n int) []string {
	safe := len(s) - 1 - n
	for i := 0; i < len(s); i++ {
		if i > safe {
			s[i] = strings.ToUpper(s[i])
		}
	}
	return s
}

//Write a function that checks if a string is a punctuation mark from a predefined list.  
//Examples: "," → true, "!" → true, "x" → false

func check(s string) bool {
	switch s {
	case ",", "!", ".", "?", ":", ";":
		return true
	default:
		return false
	}
}

func vvow(s string) bool {

	switch s[:1] {
		case "a", "e", "o", "u", "h":
			return true 
		default:
			return false 
	}
	
}

func yea(s string) string {	
	res := strings.Split(s, " ")

	for i := 0; i < len(res); i++ {
		if vvow(res[i]){
			if res[i-1] == "A" {
				res[i-1] =  "An"
			}else {
				res[i] = "A"
			}
		}
	}
	return strings.Join(res, " ")
}



// func reversedd(s string) string {
// 	result := ""
// 	for i := len(s)-1; i >= 0; i--{
// 	result += string(s[i])

// 	}
// 	return result
// }

func ttt(s string) string {
	result := []string{}
	re := strings.Fields(s)
	for _, word := range re {
		if len(word) > 5 {
			rrrrrr(word)
			result = append(result, rrrrrr(word))
		}else {
	 	result = append(result, word)
	}
	}
	return strings.Join(result, " ")
}

func rrrrrr(s string) string {
	result := ""

	for i := len(s)-1; i >= 0; i-- {
		result += string(s[i])
	}
	return result
}

func toupper(s string) string {
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func aAN(s string) string {

	switch s[:1] {
	case "a", "e", "i", "o", "u", "h":
		return "an"
	default:
		return "a"
	}

}

func anot(s string) string {
	words := strings.Fields(s)

	for i := 0; i < len(words); i ++ {
		if Chees(words[i]) {
			if words[i-1] == "A" {
				words[i-1] = "An"
			}else {
				words[i] = "A"
			}

		}
	}
	return strings.Join(words, " ")

}

func Chees(s string) bool {
	switch s[:1] {
		case "a", "e", "o", "u", "h":
			return true
		default:
			return false
	}
	
}

func Quotes(text string) string {
re := regexp.MustCompile(`'\s*(.*?)\s*'`)
return re.ReplaceAllString(text, `"$1"`)
}

func QuotesBesides(text []string) string {
	str := strings.Join(text, " ")
re := regexp.MustCompile(`\s+([.?;:,!])`)
	return re.ReplaceAllString(str, "$1")
}





func sllice(s []string, n int) []string {
	the := len(s) - 1 - n 

	for i := 0; i < len(s); i ++ {
		if i > the {
			s[i] = strings.ToUpper(s[i])
		
		}
	}
	return s
}

func add(s string) (int64, error) {
	decimal, _ := strconv.ParseInt(s, 2, 64)

	return decimal, nil
	
}


// Write a function that returns the smallest integer in a slice. Return an error if the slice is empty.

// minInSlice([]int{3, 1, 4, 1, 5, 9}) -> 1, nil

// minInSlice([]int{}) -> 0 error

func minInSlice(nums []int) (int, error) {
	if len(nums) == 0 {
		return 0, errors.New("empty slice")
	}

	min := nums[0]

	for _, value := range nums {
		if value < min {
			min = value
		}
	}

	return min, nil
}






// Write a function that returns a new slice with duplicate integers removed, preserving the original order.

// removeDups([]int{1,2,2,3,1,4,4,}) -> [1 2 3 4]

// func removeDups(nums []int) []int {
// }



func asc(s string, banner string) string  {
	file, err := os.ReadFile(banner)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	arc := strings.Split(string(file), "\n")
	sen := strings.ReplaceAll(s, "\\n", "\n")
	words := strings.Split(sen, "\n")

	var result strings.Builder

	for _, word := range words {
		if word == "" {
			result.WriteByte('\n')
			continue
		}
		for i := 0; i < 8; i++ {
			for _, char := range word {
				if char < 32 || char > 126 {
					continue
				}
				Myasc := int(char) - 32 
				start := Myasc * 9

				result.WriteString(arc[start+i+1])
			}
			result.WriteString("\n")
		}
	}
	return result.String()

}