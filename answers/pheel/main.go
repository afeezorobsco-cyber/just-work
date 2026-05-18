package main

import ("fmt")

func main(){
	input := "XYZ"
	shift := 3
	ciphered := CaesarCipher(input, shift)
	fmt.Println(ciphered)

	char := []rune{'A', 'a'} 
	fmt.Println(char)

}

func CaesarCipher(s string, shift int) string {
	result := ""
	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			result += string((char-'a'+rune(shift))%26 + 'a')
		}else if char >= 'A' && char <= 'Z' {
			result += string((char-'A'+rune(shift))%26 + 'A')
		} else {
			result += string(char)
		}
	}
	return result
}