package utils

import (
    "fmt"
    "regexp"
    "runtime"
)

// fresh print is used to print on a patch of screen repeatly

type ScreenPatch struct {
    bytes_in_line []int
    isEndLineTmp  bool
}

var endLinePattern = regexp.MustCompile("\n")

func NewScreenPatch() (screen *ScreenPatch) {
    screen = &ScreenPatch{
        bytes_in_line: []int{},
        isEndLineTmp : true,
    }
    screen.start()
    return
}

func (screen *ScreenPatch) Printf(format string, a ...interface{}) {
    if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
        result := fmt.Sprintf(format, a...)
        posArray := endLinePattern.FindAllStringIndex(result, -1)
        if posArray == nil {
            if screen.isEndLineTmp {
                screen.bytes_in_line = append(screen.bytes_in_line, len(result))
            } else {
                screen.bytes_in_line[len(screen.bytes_in_line) - 1] += len(result)
            }
            screen.isEndLineTmp = false
        } else {
            start := 0
            end := 0
            for _, pos := range posArray {
                end = pos[0]
                length := end - start
                if !screen.isEndLineTmp {
                    last_index := len(screen.bytes_in_line) - 1
                    screen.bytes_in_line[last_index] += length
                } else {
                    screen.bytes_in_line = append(screen.bytes_in_line, length)
                }
                screen.isEndLineTmp = true
                start = pos[1]
            }

            last_pos := posArray[len(posArray) - 1][1]
            if last_pos != len(result) {
                screen.bytes_in_line = append(screen.bytes_in_line, len(result) - last_pos)
                screen.isEndLineTmp = false;
            }
        }
        fmt.Printf(result)
    } else {
        fmt.Printf(format, a...)
    }
}

func (screen *ScreenPatch)Clear() {
    if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
        screen.restart()
        for _, bytes := range screen.bytes_in_line {
            fmt.Printf("%[1]*[2]s\n", bytes, "")
        }
        screen.restart()
        screen.isEndLineTmp = true
    }
    // else do nothing
}

func (screen *ScreenPatch) restart() {
    if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
        fmt.Printf("\033[u")
        fmt.Printf("\033[s")
    }
    // else do nothing
}

func (screen *ScreenPatch) start() {
    if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
        fmt.Printf("\033[s")
    }
    // else do nothing
}
