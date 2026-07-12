// go-libtor - Self-contained Tor from Go
// Copyright (c) 2018 Péter Szilágyi. All rights reserved.
// +build windows,amd64 windows,386

package libtor

/*
#define BUILDDIR ""

#include <../src/core/or/circuitmux_ewma.c>
*/
import "C"
