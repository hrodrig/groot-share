// Package xnetpin keeps golang.org/x/net in the module graph so go.sum
// retains hashes for the go.mod replace floor (make check-x-net-pin).
package xnetpin

import _ "golang.org/x/net/http2"
