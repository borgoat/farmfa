package main

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

type ReturnCode int64

// TODO export
const (
	OK ReturnCode = iota
	ENOTARECIPIENT
	EINVALIDPLAYER
	EFAILEDTOCS
	EKEYGENFAIL
	EINVALIDIDENTITY
	EDECRYPTFAIL
)

// fm_string_free frees a string returned by libfarmfa.
//
//export fm_string_free
func fm_string_free(s *C.char) {
	C.free(unsafe.Pointer(s))
}

// An empty main function is needed to build a c-shared Go lib
func main() {}
