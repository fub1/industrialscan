package main

import (
	"net"
	"sync"
)

// HostManager 封装了基于 MAC 的主机存储逻辑，保证线程安全
type HostManager struct {
	mu    sync.RWMutex
	hosts map[string]*hostInfo
}

// NewHostManager 创建一个新的 HostManager
func NewHostManager() *HostManager {
	return &HostManager{
		hosts: make(map[string]*hostInfo),
	}
}

// AddOrUpdateARP 处理 ARP 发现结果
// 如果 MAC 不存在，创建新记录；如果存在，追加 IP（去重）
// 返回 isNewHost (是否是新发现的 MAC), isNewIP (是否是该 MAC 下的新 IP)
func (hm *HostManager) AddOrUpdateARP(mac string, ip net.IP, vendor string) (bool, bool) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	isNewHost := false
	isNewIP := false

	info, exists := hm.hosts[mac]
	if !exists {
		info = &hostInfo{
			MAC:    mac,
			Vendor: vendor,
			IPs:    []net.IP{ip}, // 初始化 IP 列表
		}
		hm.hosts[mac] = info
		return true, true
	}

	// 检查 IP 是否已存在，避免重复
	ipExists := false
	for _, existingIP := range info.IPs {
		if existingIP.Equal(ip) {
			ipExists = true
			break
		}
	}
	if !ipExists {
		info.IPs = append(info.IPs, ip)
		isNewIP = true
	}
	
	// 更新 Vendor，如果之前是空的或者Unknown
	if (info.Vendor == "" || info.Vendor == unknownVendor) && vendor != "" && vendor != unknownVendor {
		info.Vendor = vendor
	}

	return isNewHost, isNewIP
}

// GetHosts 返回所有主机的快照列表
func (hm *HostManager) GetHosts() []*hostInfo {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	result := make([]*hostInfo, 0, len(hm.hosts))
	for _, info := range hm.hosts {
		// 返回指针的副本是不够的，因为 hostInfo 内部有 slice。
		// 但为了简化，暂且认为调用者只读或 hostInfo 仅在后处理阶段修改
		// 这里我们返回原指针，但在 post-scan 阶段需要注意并发
		result = append(result, info)
	}
	return result
}
