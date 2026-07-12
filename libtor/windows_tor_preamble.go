// go-libtor - Self-contained Tor from Go
// Copyright (c) 2018 Péter Szilágyi. All rights reserved.
// +build windows,amd64 windows,386

package libtor

/*
#cgo CFLAGS: -I${SRCDIR}/../tor_config
#cgo CFLAGS: -I${SRCDIR}/../windows/tor
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src/core/or
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src/ext
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src/ext/equix/include
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src/ext/equix/hashx/include
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src/ext/equix/hashx/src
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src/ext/trunnel
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src/feature/api
#cgo CFLAGS: -I${SRCDIR}/../windows/tor/src/feature/api

#cgo CFLAGS: -DED25519_CUSTOMRANDOM -DED25519_CUSTOMHASH -DED25519_SUFFIX=_donna -DLITTLE_ENDIAN
#cgo windows CFLAGS: -DEQUIX_STATIC -DHASHX_STATIC

#cgo LDFLAGS: -lm
#cgo windows LDFLAGS: -lshlwapi -lws2_32 -liphlpapi -lcrypt32 -lgdi32 -luser32 -ladvapi32 -luserenv -lshell32 -lole32
*/
import "C"
