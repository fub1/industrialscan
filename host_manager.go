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
			IPs:    []hostIP{},
		}
		hm.hosts[mac] = info
		isNewHost = true
	}

	ip4 := ip
	if ip4 != nil {
		ip4 = ip4.To4()
	}
	if ip4 != nil {
		entry := findIPEntry(info.IPs, ip4)
		if entry == nil {
			info.IPs = append(info.IPs, hostIP{
				IP:     cloneIP(ip4),
				Source: ipSourceARP,
				L2Only: false,
			})
			isNewIP = true
		} else {
			entry.Source |= ipSourceARP
			entry.L2Only = false
		}
	}
	
	// 更新 Vendor，如果之前是空的或者Unknown
	if (info.Vendor == "" || info.Vendor == unknownVendor) && vendor != "" && vendor != unknownVendor {
		info.Vendor = vendor
	}

	return isNewHost, isNewIP
}

// AddOrUpdateDCP 处理 DCP 发现结果
func (hm *HostManager) AddOrUpdateDCP(mac string, ip net.IP, mask net.IPMask, gw net.IP, name, vendorID, deviceID string, l2Only bool) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	info, exists := hm.hosts[mac]
	if !exists {
		info = &hostInfo{
			MAC: mac,
			IPs: []hostIP{},
		}
		hm.hosts[mac] = info
	}

	if ip == nil {
		ip = net.IPv4zero
	}
	ip4 := ip.To4()
	if ip4 == nil {
		ip4 = net.IPv4zero
		l2Only = true
	}

	entry := findIPEntry(info.IPs, ip4)
	if entry == nil {
		info.IPs = append(info.IPs, hostIP{
			IP:      cloneIP(ip4),
			Mask:    cloneMask(mask),
			Gateway: cloneIP(gw),
			Source:  ipSourceDCP,
			L2Only:  l2Only,
		})
	} else {
		entry.Source |= ipSourceDCP
		if entry.Mask == nil && mask != nil {
			entry.Mask = cloneMask(mask)
		}
		if entry.Gateway == nil && gw != nil {
			entry.Gateway = cloneIP(gw)
		}
		if !l2Only {
			entry.L2Only = false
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

// UpdateS7Info updates S7 specific info
func (hm *HostManager) UpdateS7Info(mac string, orderCode string, isLegacy bool, isLocked bool) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	info, exists := hm.hosts[mac]
	if !exists {
		return // Should exist if scanned
	}

	if orderCode != "" {
		if info.Model != "" {
			info.Model = info.Model + " / " + orderCode
		} else {
			info.Model = orderCode
		}
	}
	
	if isLegacy {
		info.Model = info.Model + " (S7-200 Smart/Legacy)"
	}
	
	if isLocked {
		info.Model = info.Model + " [S7 Locked]"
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

func findIPEntry(entries []hostIP, ip net.IP) *hostIP {
	for i := range entries {
		if entries[i].IP != nil && entries[i].IP.Equal(ip) {
			return &entries[i]
		}
	}
	return nil
}

func cloneIP(ip net.IP) net.IP {
	if ip == nil {
		return nil
	}
	dup := make([]byte, len(ip))
	copy(dup, ip)
	return net.IP(dup)
}

func cloneMask(mask net.IPMask) net.IPMask {
	if mask == nil {
		return nil
	}
	dup := make([]byte, len(mask))
	copy(dup, mask)
	return net.IPMask(dup)
}
