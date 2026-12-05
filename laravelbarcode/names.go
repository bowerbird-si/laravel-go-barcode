package laravelbarcode

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-barcode"
	"golang.org/x/text/unicode/norm"
)

func storageName(custom, defaultText, extension string) (string, error) {
	var name string
	if custom != "" {
		if last := strings.LastIndexAny(custom, `/\`); last >= 0 {
			custom = custom[last+1:]
		}
		ext := path.Ext(custom)
		switch strings.ToLower(ext) {
		case ".png", ".jpg", ".jpeg":
			custom = strings.TrimSuffix(custom, ext)
		}
		name = custom
	}
	if name == "" {
		name = storageSlug(defaultText)
	}
	if !validStorageStem(name) || len(name)+len(extension) > 255 {
		return "", barcode.ErrInvalidOption
	}
	return name + extension, nil
}

func validStorageStem(name string) bool {
	if name == "" || name == "." || name == ".." || !utf8.ValidString(name) || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return false
		}
	}
	device, _, _ := strings.Cut(strings.ToUpper(name), ".")
	switch device {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return false
	}
	return true
}

var latinSlugLetters = map[rune]string{
	'æ': "ae", 'ð': "d", 'ø': "o", 'þ': "th", 'ß': "ss",
	'đ': "d", 'ħ': "h", 'ı': "i", 'ĳ': "ij", 'ĸ': "k", 'ł': "l", 'ŀ': "l",
	'ŋ': "n", 'œ': "oe", 'ŧ': "t", 'ſ': "s", 'ŉ': "n",
}

func storageSlug(input string) string {
	var out strings.Builder
	gap := false
	appendWord := func(s string) {
		if gap && out.Len() > 0 {
			out.WriteByte('-')
		}
		gap = false
		out.WriteString(s)
	}
	for _, r := range input {
		switch {
		case r == '-' || r == '_' || r == ' ' || (r >= '\t' && r <= '\r'):
			gap = true
		case r == '@':
			gap = true
			appendWord("at")
			gap = true
		case r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z':
			appendWord(string(unicode.ToLower(r)))
		case r >= 0xc0 && r <= 0x17f && unicode.IsLetter(r):
			lower := unicode.ToLower(r)
			if replacement := latinSlugLetters[lower]; replacement != "" {
				appendWord(replacement)
				continue
			}
			for _, base := range norm.NFD.String(string(lower)) {
				if base >= 'a' && base <= 'z' {
					appendWord(string(base))
				}
			}
		}
	}
	return out.String()
}
