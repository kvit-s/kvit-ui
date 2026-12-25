//go:build !unix

package main

import "os"

// openOwn gives nil: folders are not locked here, so go commands build where they would
// without testroom.
func openOwn(string) *os.File { return nil }

func lockAlone(*os.File) bool { return false }
func lockShared(*os.File)     {}
