package main

import (
	"net"
	"sync"
	"testing"
)

func TestHostManager_AddOrUpdateARP(t *testing.T) {
	hm := NewHostManager()
	mac := "00:11:22:33:44:55"
	ip1 := net.ParseIP("192.168.1.10")
	ip2 := net.ParseIP("192.168.1.11")

	// 1. 添加新主机
	hm.AddOrUpdateARP(mac, ip1, "VendorA")
	hosts := hm.GetHosts()
	if len(hosts) != 1 {
		t.Fatalf("Expected 1 host, got %d", len(hosts))
	}
	if hosts[0].MAC != mac {
		t.Errorf("Expected MAC %s, got %s", mac, hosts[0].MAC)
	}
	if len(hosts[0].IPs) != 1 || !hosts[0].IPs[0].IP.Equal(ip1) {
		t.Errorf("IP verification failed")
	}

	// 2. 添加相同主机的相同 IP (去重测试)
	hm.AddOrUpdateARP(mac, ip1, "VendorA")
	hosts = hm.GetHosts()
	if len(hosts[0].IPs) != 1 {
		t.Errorf("Expected 1 IP after duplicate add, got %d", len(hosts[0].IPs))
	}

	// 3. 添加相同主机的新 IP (多 IP 测试)
	hm.AddOrUpdateARP(mac, ip2, "VendorA")
	hosts = hm.GetHosts()
	if len(hosts[0].IPs) != 2 {
		t.Errorf("Expected 2 IPs, got %d", len(hosts[0].IPs))
	}
}

func TestHostManager_Concurrency(t *testing.T) {
	hm := NewHostManager()
	mac := "AA:BB:CC:DD:EE:FF"
	vendor := "ConcurrentVendor"
	var wg sync.WaitGroup

	// 并发写入
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(val int) {
			defer wg.Done()
			// 模拟不同的 IP
			ip := net.IPv4(192, 168, 1, byte(val))
			hm.AddOrUpdateARP(mac, ip, vendor)
		}(i)
	}

	// 并发读取
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = hm.GetHosts()
		}()
	}

	wg.Wait()

	hosts := hm.GetHosts()
	if len(hosts) != 1 {
		t.Fatalf("Expected 1 host, got %d", len(hosts))
	}
	// 应该有 100 个不重复的 IP (假设 IPv4 转换逻辑正确且无碰撞)
	// 注意：net.IPv4 返回的是 IPv4 格式，ParseIP 可能是 IPv6 映射。
	// 这里只要不 Panic 且数量合理即可，具体去重逻辑已在单线程测试中验证。
	if len(hosts[0].IPs) != 100 {
		t.Errorf("Expected 100 IPs, got %d", len(hosts[0].IPs))
	}
}
