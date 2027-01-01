package main

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"
)

// A sleeping TV can accept TCP but never complete the TLS handshake.
func (r remote) reachable() error {
	cert, err := tls.LoadX509KeyPair(filepath.Join(r.dir, "cert.pem"), filepath.Join(r.dir, "key.pem"))
	if err != nil {
		return err
	}
	d := net.Dialer{Timeout: 3 * time.Second}
	c, err := tls.DialWithDialer(&d, "tcp", net.JoinHostPort(r.ip, "6466"), &tls.Config{
		Certificates: []tls.Certificate{cert},
		// Android TV uses a self-signed certificate, as in gtvkeys.
		InsecureSkipVerify: true,
	})
	if err != nil {
		return err
	}
	closeConn(c)
	return nil
}

func magicPacket(mac string) ([]byte, error) {
	addr, err := net.ParseMAC(mac)
	if err != nil || len(addr) != 6 {
		return nil, fmt.Errorf("invalid TV_MAC")
	}
	return append(bytes.Repeat([]byte{0xff}, 6), bytes.Repeat(addr, 16)...), nil
}

func (r remote) wake() error {
	packet, err := magicPacket(os.Getenv("TV_MAC"))
	if err != nil {
		return err
	}
	addr := os.Getenv("TV_BROADCAST")
	if addr == "" {
		addr = "255.255.255.255"
	}
	ip := net.ParseIP(addr).To4()
	if ip == nil {
		return fmt.Errorf("invalid TV_BROADCAST")
	}
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: ip, Port: 9})
	if err != nil {
		return err
	}
	defer closeConn(c)
	if _, err = c.Write(packet); err != nil {
		return err
	}
	time.Sleep(4 * time.Second)
	return r.reachable()
}

func closeConn(c net.Conn) {
	if err := c.Close(); err != nil {
		log.Printf("close TV connection: %v", err)
	}
}
