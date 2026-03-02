package sohucs

import (
	"fmt"
	"testing"
)

var url_instances = []string{
    "scs://example_on_bjcnc",
    "scs://helloworld",
}

func TestParseSCSUrl(t *testing.T) {
    // url := `scs://`
    for _, url := range url_instances {
        scsurl, err := ParseSCSURL(url)
        fmt.Println("--------example")
        fmt.Println("origin url :", url)
        fmt.Println("scsurl :", scsurl)
        if err != nil {
            t.Error(err.Error())
            fmt.Println("--------Failed")
        } else {
            fmt.Println("--------Success")
        }
    }
}
