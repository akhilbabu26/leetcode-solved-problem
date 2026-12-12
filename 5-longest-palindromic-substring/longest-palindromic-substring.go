
func longestPalindrome(s string) string {
	if len(s) <= 1 {
		return s
	}

	start, maxLen := 0, 1

	expand := func(left, right int) {
		for left >= 0 && right < len(s) && s[left] == s[right] {
			if right-left+1 > maxLen {
				start = left
				maxLen = right - left + 1
			}
			left--
			right++
		}
	}

	for i := 0; i < len(s); i++ {
		expand(i, i)   // Odd-length palindromes (e.g., "aba")
		expand(i, i+1) // Even-length palindromes (e.g., "abba")
	}

	return s[start : start+maxLen]
}

func Palindromic(s string)bool{
    str := []rune(s)

    for i, j := 0, len(str)-1; i < j; i, j = i+1, j-1{
        str[i], str[j] = str[j], str[i]
    }

    return string(str) == s
}