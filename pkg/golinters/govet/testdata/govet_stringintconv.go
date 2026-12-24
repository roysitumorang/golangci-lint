//go:build go1.27

//golangcitest:args -Egovet
package testdata

import "fmt"

// As of go1.28, the compiler rejects conversions from arbitrary integers to strings,
// the build constraint selects an older language version.

func GovetStringIntConv() {
	i := 42
	fmt.Println("i = " + string(i)) // want "stringintconv: conversion from int to string yields a string of one rune, not a string of digits"
}
