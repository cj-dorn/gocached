package server

import (
	"errors"
	"fmt"
	handler "memcached/command_handler"
	"memcached/consts"
	"memcached/protocol"
	"memcached/protocol/storage/lru"
	"net"
	"strconv"
	"strings"
	"time"
)

type MemcachedServer struct {
	IPAddr string
	Port   uint16

	Database *lru.Cache
	Handler  *handler.CommandCache
}

func NewServer(ipAddr string, Port uint16, cacheSize int, maxTtl time.Duration) (*MemcachedServer, error) {
	cache := lru.NewCache(cacheSize, maxTtl)

	commandCache := handler.CommandCache{
		Registry: make(map[string]handler.CommandHandler),
	}

	err := commandCache.DefaultLoad()
	if err != nil {
		return nil, err
	}

	return &MemcachedServer{
		IPAddr:   ipAddr,
		Port:     Port,
		Database: &cache,
		Handler:  &commandCache,
	}, nil
}

func validateAddress(ip string) bool {
	if !strings.Contains(ip, ".") {
		return false
	}

	splitOctets := strings.Split(ip, ".")
	for _, octet := range splitOctets {
		if _, err := strconv.ParseUint(octet, 10, 16); err != nil {
			return false
		}
	}

	return len(splitOctets) == 4
}

func connectionHandler(m *MemcachedServer, conn net.Conn) error {

	defer conn.Close()
	for {
		buffer := make([]byte, 1024)
		size, err := conn.Read(buffer)
		if err != nil {
			return err
		}

		entry, err := protocol.NewEntryFromRaw(string(buffer[:size]))
		if err != nil {
			return err
		}

		message, err := m.Handler.Invoke(entry.Tag(), entry, m.Database)

		if err != nil {
			conn.Write([]byte(consts.SERVER_ERROR))
			continue
		}

		if _, err := conn.Write([]byte(message)); err != nil {
			println(err.Error())
		}

	}

}

func (m *MemcachedServer) Start() error {
	if !validateAddress(m.IPAddr) {
		return errors.New("MemcachedServer: invalid ip address passed")
	}

	formattedAddr := fmt.Sprintf("%s:%d", m.IPAddr, m.Port)

	server, err := net.Listen("tcp4", formattedAddr)
	if err != nil {
		return err
	}

	for {

		conn, err := server.Accept()
		if err != nil {
			println(err.Error())
			continue
		}

		go connectionHandler(m, conn)

	}

}
