package sohucs

import (
    "testing"
    "fmt"
)

func TestParseCDN(t *testing.T) {
    instances := []string{
        "scs://bucket/a/b.jpg",
        "https://www.baidu.com/",
        "http://",
        "hello.world.///com",
    }

    for _, instance := range instances {
        cpath, err := ParseCDNPath(instance)
        if err != nil {
            t.Error(err)
        } else {
            fmt.Println("-------one instance--------")
            fmt.Println("origin string=", instance)
            fmt.Println("Protocol=", cpath.Protocol)
            fmt.Println("CName=", cpath.CName)
            fmt.Println("Object=", cpath.Object)
            fmt.Println("IsDir=", cpath.IsDir)
            fmt.Println("string=", cpath)
        }
    }
}
