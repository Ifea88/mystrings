package mystrings

// Reverse returns its argument string reversed rune-wise left to right.
// Note that we need to captize the first letter of the function name to make it public, so that it can be used in other packages.
// This function takes a string as input, converts it to a slice of runes, and then reverses the order of the runes in place. Finally, it converts the slice of runes back to a string and returns it.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
