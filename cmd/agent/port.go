package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"strings"
)

// 随机端口范围与黑名单（与 install.sh 的 RT_PORT_* 保持一致）。
const (
	portMin   = 10000
	portMax   = 65535
	portTries = 50
)

// portBlacklist 常见服务端口，避免随机撞上已有服务。
// 与 install.sh 的 RT_PORT_BLACKLIST 保持同一份清单。
var portBlacklist = map[int]bool{
	10000: true, 11211: true, 15672: true, 16379: true, 22222: true,
	27017: true, 33060: true, 50000: true, 50070: true, 61616: true,
	2049: true, 2375: true, 2376: true, 3000: true, 3306: true,
	4000: true, 4369: true, 5000: true, 5432: true, 5601: true,
	5672: true, 5900: true, 6379: true, 7000: true, 8000: true,
	8008: true, 8080: true, 8081: true, 8088: true, 8443: true,
	8888: true, 9000: true, 9090: true, 9091: true, 9092: true,
	9200: true, 9300: true, 9418: true, 9999: true, 10809: true,
	11212: true, 27018: true, 28017: true, 50051: true, 50052: true,
	25565: true,
}

// portAvailable 检测端口是否可绑定。逐个尝试监听再立即关闭，
// 覆盖 IPv4/IPv6 双栈占用（只查 /proc/net/tcp 会漏 IPv6）。
func portAvailable(port int) bool {
	addr := ":" + strconv.Itoa(port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// randomPort 生成一个可用端口：不在黑名单、未被占用。
// 全部尝试失败时返回错误，由调用方决定降级策略。
func randomPort() (int, error) {
	span := int64(portMax - portMin + 1)
	for i := 0; i < portTries; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(span))
		if err != nil {
			return 0, fmt.Errorf("生成随机端口失败: %w", err)
		}
		port := portMin + int(n.Int64())
		if portBlacklist[port] {
			continue
		}
		if !portAvailable(port) {
			continue
		}
		return port, nil
	}
	return 0, fmt.Errorf("连续 %d 次随机端口都冲突（黑名单或已占用）", portTries)
}

// randomListenAddr 返回随机监听地址，形如 ":23456"。
func randomListenAddr() (string, error) {
	port, err := randomPort()
	if err != nil {
		return "", err
	}
	return ":" + strconv.Itoa(port), nil
}

// listenPort 从监听地址提取端口号；无法解析时返回 0。
func listenPort(listen string) int {
	_, portStr, err := net.SplitHostPort(listen)
	if err != nil {
		return 0
	}
	port, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil {
		return 0
	}
	return port
}
