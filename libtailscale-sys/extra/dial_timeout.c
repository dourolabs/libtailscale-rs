#include "tailscale.h"
#include <stdint.h>

extern int TsnetDialTimeout(int sd, char* net, char* addr, uint64_t timeoutMs, int* connOut);

int tailscale_dial_timeout(tailscale sd, const char* network, const char* addr, uint64_t timeout_ms, tailscale_conn* conn_out) {
	return TsnetDialTimeout(sd, (char*)network, (char*)addr, timeout_ms, (int*)conn_out);
}
