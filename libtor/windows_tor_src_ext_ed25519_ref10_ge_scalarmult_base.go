// go-libtor - Self-contained Tor from Go
// Copyright (c) 2018 Péter Szilágyi. All rights reserved.
// +build windows,amd64 windows,386

package libtor

/*
#define BUILDDIR ""

#include <../src/ext/ed25519/ref10/ge_scalarmult_base.c>
*/
import "C"
