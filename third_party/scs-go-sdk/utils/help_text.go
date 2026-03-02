package utils

import (
	"regexp"
	"runtime"
	"strings"
)

var MetaInfoItem = [...]string{
	"^cache-control$",
	"^content-disposition$",
	"^content-type$",
	"^expires$",
	"^content-encodings$",
	"^x-scs-meta-.*",
}

func IsMatchMetaInfoFormat(str string) bool {
	for _, regexpstr := range MetaInfoItem {
		if match, err := regexp.Match(regexpstr, []byte(strings.ToLower(str))); match && err == nil {
			return true
		}
	}
	return false
}

// this function don't check the key name has a legeal format
func FormatMetaInfo(keyvalue map[string]string) (metainfo string) {
	metainfo = "{\n"
	for key, value := range keyvalue {
		metainfo += key + ":\"" + value + "\",\n"
	}
	metainfo += "}\n"
	return
}

type HelpText struct {
	Brief  string
	Detail string
	Intro  string
}

func Translate(data string) string {
	// Bolt
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		reg := regexp.MustCompile("<B>")
		data = reg.ReplaceAllString(data, "\033[1m")
		reg = regexp.MustCompile("</B>")
		data = reg.ReplaceAllString(data, "\033[0m")
	} else {
		reg := regexp.MustCompile("<B>")
		data = reg.ReplaceAllString(data, "")
		reg = regexp.MustCompile("</B>")
		data = reg.ReplaceAllString(data, "")
	}

	return data
}
