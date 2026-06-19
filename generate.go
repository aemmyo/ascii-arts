package main

func GenerateArt(input string, banner string) string {
	lines, err := loadBanner(banner)
	if err != nil {
		// error check
		return "error in reading input"
	}

	// a map lets us look up any characters
	charMap := make(map[string][]string)

	// ASCII printable characters
	for i := 0; i < 95; i++ {
		ch := string(rune(32 + i))

		charMap[ch] = lines[i*9+1 : i*9+8+1]
	}

	return render(input, charMap)
}
