package testutil

import (
    "fmt"
    "testing"
)

type TestInstance interface {
    Test(*testing.T)
    fmt.Stringer
}

func RunTestSets(t *testing.T, instanceSets [][]TestInstance) {
    for _, instanceSet := range instanceSets {
        for _, instance := range instanceSet {
            instance.Test(t)
        }
    }
}

/*
func RunTestSetGroup (t *testing.TB, setGroup *map[string][]TestInstance, category string) {
    testSets := GetTestSet(category)
    for _, setName := range testSets {
        for _, instance := range (*setGroup)[setName] {
            instance.Test(t)
        }
    }
}
*/
/*
func GetTestSet(category string) []string {
    return testSetGroupConf[category]
}
*/
