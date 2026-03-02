package sohucs

const (
	kReadAuthority int = iota
	kUnReadAuthority
)

var Authority = map[string]int{
	"r":      kReadAuthority,
	"read":   kReadAuthority,
	"ur":     kUnReadAuthority,
	"unread": kUnReadAuthority,
}
