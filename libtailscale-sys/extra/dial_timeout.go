package main

//#include "errno.h"
//#include <stdint.h>
import "C"

import (
	"context"
	"math"
	"time"
)

const maxDialTimeoutMs = uint64(math.MaxInt64 / int64(time.Millisecond))

//export TsnetDialTimeout
func TsnetDialTimeout(sd C.int, network, addr *C.char, timeoutMs C.uint64_t, connOut *C.int) C.int {
	s := getServer(sd)
	if s == nil {
		return C.EBADF
	}
	ms := uint64(timeoutMs)
	if ms > maxDialTimeoutMs {
		ms = maxDialTimeoutMs
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(ms)*time.Millisecond)
	defer cancel()

	netConn, err := s.s.Dial(ctx, C.GoString(network), C.GoString(addr))
	if err != nil {
		return s.recErr(err)
	}
	s.started = true
	if err := newConn(s, netConn, connOut); err != nil {
		netConn.Close()
		return s.recErr(err)
	}
	return 0
}
