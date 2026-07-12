// go-libtor - Self-contained Tor from Go
// Copyright (c) 2018 Péter Szilágyi. All rights reserved.
// +build windows,amd64 windows,386

package libtor

/*
#cgo CFLAGS: -I${SRCDIR}/../openssl_config
#cgo CFLAGS: -I${SRCDIR}/../windows/openssl
#cgo CFLAGS: -I${SRCDIR}/../windows/openssl/include
#cgo CFLAGS: -I${SRCDIR}/../windows/openssl/crypto/ec/curve448
#cgo CFLAGS: -I${SRCDIR}/../windows/openssl/crypto/ec/curve448/arch_32
#cgo CFLAGS: -I${SRCDIR}/../windows/openssl/crypto/modes
#cgo CFLAGS: -I${SRCDIR}/../windows/openssl/include/openssl
*/
import "C"
