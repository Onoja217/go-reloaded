package processor

import (
	"strconv"
	"strings"
	"unicode"
)

func ProcessText(text string) string {
	words := strings.Fields(text)
	result := []string{}

	for i := 0; i < len(words); i++ {

		word := words[i]

		// ---------- Hex ----------
		if word == "(hex)" && len(result) > 0 {
			if value, err := strconv.ParseInt(result[len(result)-1], 16, 64); err == nil {
				result[len(result)-1] = strconv.FormatInt(value, 10)
			}
			continue
		}

		// ---------- Bin ----------
		if word == "(bin)" && len(result) > 0 {
			if value, err := strconv.ParseInt(result[len(result)-1], 2, 64); err == nil {
				result[len(result)-1] = strconv.FormatInt(value, 10)
			}
			continue
		}
		// ---------- Modifier detection ----------
		if strings.HasPrefix(word, "(") && strings.HasSuffix(word, ")") {

			content := strings.Trim(word, "()")
			parts := strings.Split(content, ",")

			command := strings.ToLower(strings.TrimSpace(parts[0]))

			count := 1
			if len(parts) > 1 {
				if n, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
					count = n
				}
			}

			applyCountedModifier(result, command, count)
			continue
		}


		result = append(result, word)
	}

	text = strings.Join(result, " ")
	text = fixPunctuation(text)
	text = fixQuotes(text)
	text = fixArticles(text)

	return text
}

// ---------- Modifier application ----------
func applyCountedModifier(result []string, command string, count int) {
	if len(result) < count {
		count = len(result)
	}

	for i := 1; i <= count; i++ {
		idx := len(result) - i

		switch command {

		case "up":
			result[idx] = strings.ToUpper(result[idx])

		case "low":
			result[idx] = strings.ToLower(result[idx])

		case "cap":
			w := strings.ToLower(result[idx])
			if len(w) > 0 {
				result[idx] = strings.ToUpper(w[:1]) + w[1:]
			}
		}
	}
}

// ---------- Punctuation ----------
func fixPunctuation(text string) string {
	punct := []string{",", ".", "!", "?", ":", ";"}

	for _, p := range punct {
		text = strings.ReplaceAll(text, " "+p, p)
	}

	// ensure space after comma if missing
	text = strings.ReplaceAll(text, ",", ", ")

	// remove double spaces created
	text = strings.ReplaceAll(text, "  ", " ")

	text = strings.ReplaceAll(text, " ...", "...")
	text = strings.ReplaceAll(text, "... ", "... ")

	return strings.TrimSpace(text)
}

// ---------- Quotes ----------
func fixQuotes(text string) string {
	var builder strings.Builder
	inQuote := false

	for _, r := range text {
		if r == '\'' {
			builder.WriteRune('\'')
			inQuote = !inQuote
			continue
		}

		if inQuote && unicode.IsSpace(r) {
			continue
		}

		builder.WriteRune(r)
	}

	return builder.String()
}

// ---------- Article rule ----------
func fixArticles(text string) string {
	words := strings.Fields(text)

	vowels := "aeiouhAEIOUH"

	for i := 0; i < len(words)-1; i++ {

		if strings.ToLower(words[i]) == "a" {

			next := words[i+1]

			if len(next) > 0 && strings.ContainsRune(vowels, rune(next[0])) {

				if unicode.IsUpper(rune(words[i][0])) {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}

	return strings.Join(words, " ")
}
