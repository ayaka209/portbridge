package main

/*
#cgo CFLAGS: -I${SRCDIR}/third_party/libzt/include
#cgo darwin LDFLAGS: ${SRCDIR}/third_party/libzt/lib/libzt.a -lc++
#cgo linux LDFLAGS: ${SRCDIR}/third_party/libzt/lib/libzt.a -lstdc++ -lpthread
#include <stdlib.h>
#include <string.h>
#include "ZeroTierSockets.h"

static int pb_listen(int port) {
	int fd = zts_bsd_socket(ZTS_AF_INET, ZTS_SOCK_STREAM, 0);
	if (fd < 0) {
		return fd;
	}
	struct zts_sockaddr_in addr;
	memset(&addr, 0, sizeof(addr));
	addr.sin_len = sizeof(addr);
	addr.sin_family = ZTS_AF_INET;
	addr.sin_port = (zts_in_port_t)(((port & 0xff) << 8) | ((port >> 8) & 0xff));
	addr.sin_addr.s_addr = ZTS_INADDR_ANY;
	if (zts_bsd_bind(fd, (struct zts_sockaddr*)&addr, sizeof(addr)) < 0) {
		zts_bsd_close(fd);
		return ZTS_ERR_SERVICE;
	}
	if (zts_bsd_listen(fd, 128) < 0) {
		zts_bsd_close(fd);
		return ZTS_ERR_SERVICE;
	}
	return fd;
}

static int pb_accept(int fd) {
	struct zts_sockaddr_storage peer;
	zts_socklen_t peerLen = sizeof(peer);
	return zts_bsd_accept(fd, (struct zts_sockaddr*)&peer, &peerLen);
}
*/
import "C"

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"path/filepath"
	"strconv"
	"time"
	"unsafe"
)

const ztNetworkIDLength = 16

func parseZeroTierNetwork(value string) (uint64, error) {
	if len(value) != ztNetworkIDLength {
		return 0, fmt.Errorf("zerotier network ID must be %d hex digits", ztNetworkIDLength)
	}
	id, err := strconv.ParseUint(value, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("zerotier network ID %q: %w", value, err)
	}
	return id, nil
}

func waitFor(timeout time.Duration, ready func() bool) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ready() {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	return ready()
}

func startZeroTier(stateDir string, networkID uint64, specs []forwardSpec) error {
	storage := C.CString(filepath.Join(stateDir, "zerotier"))
	defer C.free(unsafe.Pointer(storage))

	if rc := C.zts_init_from_storage(storage); rc != C.ZTS_ERR_OK {
		return fmt.Errorf("zerotier init storage: code %d", rc)
	}
	if rc := C.zts_node_start(); rc != C.ZTS_ERR_OK {
		return fmt.Errorf("zerotier node start: code %d", rc)
	}
	if !waitFor(2*time.Minute, func() bool { return C.zts_node_is_online() == 1 }) {
		return errors.New("zerotier node did not come online")
	}

	id := C.uint64_t(networkID)
	if rc := C.zts_net_join(id); rc != C.ZTS_ERR_OK {
		return fmt.Errorf("zerotier join %016x: code %d", networkID, rc)
	}
	fmt.Printf("zerotier: joining network %016x, approve the node in the controller if needed\n", networkID)
	ready := func() bool {
		return C.zts_net_transport_is_ready(id) == 1 && C.zts_addr_is_assigned(id, C.ZTS_AF_INET) == 1
	}
	if !waitFor(5*time.Minute, ready) {
		return errors.New("zerotier network not ready, check authorization in the controller")
	}

	var buf [64]C.char
	if rc := C.zts_addr_get_str(id, C.ZTS_AF_INET, &buf[0], C.uint(len(buf))); rc != C.ZTS_ERR_OK {
		return fmt.Errorf("zerotier read address: code %d", rc)
	}
	address := C.GoString(&buf[0])
	fmt.Printf("zerotier: joined network %016x, address %s\n", networkID, address)

	for _, spec := range specs {
		port, _ := strconv.Atoi(spec.port)
		fd := C.pb_listen(C.int(port))
		if fd < 0 {
			return fmt.Errorf("zerotier listen on port %s: code %d", spec.port, fd)
		}
		listener := &ztListener{fd: fd, port: port}
		fmt.Printf("zerotier: %s:%s -> %s\n", address, spec.port, spec.target)
		go serve(listener, spec.target)
	}
	log.Print("zerotier: ready")
	return nil
}

type ztListener struct {
	fd   C.int
	port int
}

func (l *ztListener) Accept() (net.Conn, error) {
	fd := C.pb_accept(l.fd)
	if fd < 0 {
		return nil, fmt.Errorf("zerotier accept: code %d", fd)
	}
	return &ztConn{fd: fd}, nil
}

func (l *ztListener) Close() error {
	if rc := C.zts_bsd_close(l.fd); rc != C.ZTS_ERR_OK {
		return fmt.Errorf("zerotier close listener: code %d", rc)
	}
	return nil
}

func (l *ztListener) Addr() net.Addr {
	return &net.TCPAddr{Port: l.port}
}

type ztConn struct {
	fd C.int
}

func (c *ztConn) Read(buf []byte) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}
	n := C.zts_bsd_read(c.fd, unsafe.Pointer(&buf[0]), C.size_t(len(buf)))
	if n == 0 {
		return 0, io.EOF
	}
	if n < 0 {
		return 0, fmt.Errorf("zerotier read: code %d", n)
	}
	return int(n), nil
}

func (c *ztConn) Write(buf []byte) (int, error) {
	written := 0
	for written < len(buf) {
		n := C.zts_bsd_write(c.fd, unsafe.Pointer(&buf[written]), C.size_t(len(buf)-written))
		if n <= 0 {
			return written, fmt.Errorf("zerotier write: code %d", n)
		}
		written += int(n)
	}
	return written, nil
}

func (c *ztConn) Close() error {
	if rc := C.zts_bsd_close(c.fd); rc != C.ZTS_ERR_OK {
		return fmt.Errorf("zerotier close: code %d", rc)
	}
	return nil
}

func (c *ztConn) LocalAddr() net.Addr {
	return &net.TCPAddr{}
}

func (c *ztConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{}
}

func (c *ztConn) SetDeadline(time.Time) error {
	return nil
}

func (c *ztConn) SetReadDeadline(time.Time) error {
	return nil
}

func (c *ztConn) SetWriteDeadline(time.Time) error {
	return nil
}
