package main

import (
	"fmt"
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

// AddOrUpdateDCP 处理 DCP 发现结果
func (hm *HostManager) AddOrUpdateDCP(mac string, ip net.IP, name, vendorID, deviceID string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	info, exists := hm.hosts[mac]
	if !exists {
		info = &hostInfo{
			MAC: mac,
			IPs: []net.IP{}, 
		}
		hm.hosts[mac] = info
	}

	// Update IP if valid (DCP might return 0.0.0.0)
	if ip != nil && !ip.IsUnspecified() {
		exists := false
		for _, existing := range info.IPs {
			if existing.Equal(ip) {
				exists = true
				break
			}
		}
		if !exists {
			info.IPs = append(info.IPs, ip)
		}
	}

	if name != "" {
		info.ProfinetName = name
		// Also add to Names for visibility
		nameExists := false
		for _, n := range info.Names {
			if n == name {
				nameExists = true
				break
			}
		}
		if !nameExists {
			info.Names = append(info.Names, name)
		}
	}
	
	if vendorID != "" || deviceID != "" {
		// If model is empty or just generic, update it
		info.Model = fmt.Sprintf("VID:%s DID:%s", vendorID, deviceID)
	}
}

// GetHosts 返回所有主机的快照列表
func (hm *HostManager) GetHosts() []*hostInfo {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	result := make([]*hostInfo, 0, len(hm.hosts))
	for _, info := range hm.hosts {
		result = append(result, info)
	}
	return result
}