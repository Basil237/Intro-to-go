package main

import "fmt"

func isMatchSimple(s string, p string) bool {
	// 1. Base Case: If the pattern is empty, the match is true only if the string is also empty.
	if len(p) == 0 {
		return len(s) == 0
	}

	// 2. Check if the current characters match (literal character or '.')
	// 'firstMatch' is true if:
	// a) There is still text left in 's' to compare (len(s) > 0)
	// b) AND the first character of 'p' is a '.' OR it exactly matches
	//    the first character of 's'.
	firstMatch := len(s) > 0 && (p[0] == '.' || s[0] == p[0])

	// 3. Recurse or Return False
	// If the current character matched, we try to match the rest of the strings
	// using slicing (s[1:] means the substring starting from index 1 to the end).
	if firstMatch {
		return isMatchSimple(s[1:], p[1:])
	} else {
		// If the first characters didn't match (and the pattern wasn't a '.'),
		// the entire match fails immediately.
		return false
	}
}

// Example Usage function
func main() {
	fmt.Printf("'abc' matched with 'abc': %v\n", isMatchSimple("abc", "abc")) // true
	fmt.Printf("'abc' matched with 'a.c': %v\n", isMatchSimple("abc", "a.c")) // true
	fmt.Printf("'abc' matched with 'axc': %v\n", isMatchSimple("abc", "axc")) // false
	fmt.Printf("'abc' matched with 'ab': %v\n", isMatchSimple("abc", "ab"))   // false
	fmt.Printf("'ab' matched with 'a.': %v\n", isMatchSimple("ab", "a."))     // true
}
//Added test comment for review
