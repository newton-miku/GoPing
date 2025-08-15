package goping

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"net"
	"os"
	"time"
)

var (
	timeout time.Duration
	ipv4    bool
	ttl     int
	size    int
	count   int
	icmp    = &ICMP{
		Type:        8,
		Code:        0,
		CheckSum:    0,
		ID:          1,
		SequenceNum: 1,
	}
)

var (
	ErrTimeout = errors.New("timeout")
)

func init() {
	timeoutMs := flag.Int64("w", 3000, "timeout")
	timeout = time.Duration(*timeoutMs) * time.Millisecond
	flag.BoolVar(&ipv4, "4", true, "Force Use IPv4")
	flag.IntVar(&ttl, "i", 64, "ttl")
	flag.IntVar(&size, "l", 32, "packet size")
	flag.IntVar(&count, "n", 4, "Send ping count")
	flag.Parse()
}

type ICMP struct {
	Type        uint8
	Code        uint8
	CheckSum    uint16
	ID          uint16
	SequenceNum uint16
}

type PingResult struct {
	Host     string
	CostTime int64
	Err      error
	RespSize int
	RespIP   net.IP
	TTL      uint8
	Success  bool
}

func SingelPing(host string) (resp PingResult, err error) {
	protocol := "ip4:icmp"
	if ipv4 {
		protocol = "ip4:icmp"
	}
	resp.Success = false
	conn, err := net.DialTimeout(protocol, host, timeout)
	if err != nil {
		if os.IsTimeout(err) {
			err = ErrTimeout
		}
		return
	}
	defer conn.Close()
	data := make([]byte, size)

	// 创建数据包 buffer
	var buffer bytes.Buffer
	// 写入ICMP头
	binary.Write(&buffer, binary.BigEndian, icmp)
	// 写入数据
	binary.Write(&buffer, binary.BigEndian, data)

	data = buffer.Bytes()
	sum := Checksum(data)
	data[2] = byte(sum >> 8)
	data[3] = byte(sum)
	start := time.Now()
	conn.SetDeadline(start.Add(timeout))
	_, err = conn.Write(data)
	if err != nil {
		// 写出错
		return
	}
	buf := make([]byte, 2<<16)
	n, err := conn.Read(buf)
	if err != nil {
		// 读出错
		if os.IsTimeout(err) {
			// 超时
			err = ErrTimeout
		}
		return
	}
	return PingResult{
		Success:  true,
		CostTime: time.Now().Sub(start).Nanoseconds() / 1000000,
		Host:     host,
		// 从buf解析ip
		RespIP: net.IP(buf[12:16]),
		// 从buf解析响应报文长度
		RespSize: n - 28,
		TTL:      buf[8],
	}, nil
}

func Checksum(data []byte) uint16 {
	lenth := len(data)
	data[1] = 1
	index := 0
	var sum uint32
	for lenth > 1 {
		sum += uint32(data[index])<<8 + uint32(data[index+1])
		index += 2
		lenth -= 2
	}
	if lenth > 0 {
		sum += uint32(data[index])
	}
	for sum>>16 > 0 {
		sum = sum>>16 + (sum & 0xffff)
	}
	return ^uint16(sum)
}
