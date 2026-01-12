package dcp

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
)

const (
	EtherTypeProfinet = 0x8892
	FrameIDIdentifyReq = 0xFEFE
	FrameIDIdentifyRes = 0xFEFF

	ServiceIDIdentify = 0x05
	ServiceTypeRequest = 0x00
	ServiceTypeResponseSuccess = 0x01

	// DCP Option/Suboption codes
	OptionIP = 0x01
	SubOptionIPParameter = 0x02 // MAC, IP, Subnet, Gateway

	OptionDeviceProperties = 0x02
	SubOptionNameOfStation = 0x02
	SubOptionDeviceID = 0x03 // VendorID, DeviceID
	SubOptionDeviceOptions = 0x05 // Hardware/Software revision
)

// ProfinetDCPHeader is the header after Ethernet
type ProfinetDCPHeader struct {
	FrameID       uint16
	ServiceID     uint8
	ServiceType   uint8
	Xid           uint32
	ResponseDelay uint16
	DataLength    uint16
}

// DCPBlock represents a TLV block
type DCPBlock struct {
	Option    uint8
	SubOption uint8
	Length    uint16
	Data      []byte
}

type DCPPacket struct {
	Header ProfinetDCPHeader
	Blocks []DCPBlock
}

// IdentifyRequestPayload builds the payload for an Identify Request (All Selector)
func IdentifyRequestPayload(xid uint32) []byte {
	// FrameID(2) + ServiceID(1) + ServiceType(1) + Xid(4) + ResponseDelay(2) + DataLength(2)
	// + Block(Option(1)+Sub(1)+Len(2)+Data(2))
	// Total essential bytes: 16
	
	// Ethernet min payload size is 46 bytes (60 - 14 header). 
	// We need to pad.
	
	length := 16
	padding := 46 - length
	if padding < 0 {
		padding = 0
	}

	buf := make([]byte, length + padding) 
	
	// Header
	binary.BigEndian.PutUint16(buf[0:2], FrameIDIdentifyReq)
	buf[2] = ServiceIDIdentify
	buf[3] = ServiceTypeRequest
	binary.BigEndian.PutUint32(buf[4:8], xid)
	binary.BigEndian.PutUint16(buf[8:10], 0x0001) // ResponseDelay
	binary.BigEndian.PutUint16(buf[10:12], 4) // DataLength: 4 bytes for the block below

	// Block: All Selector
	buf[12] = 0xFF // Option: All Selector
	buf[13] = 0xFF // SubOption: All Selector
	binary.BigEndian.PutUint16(buf[14:16], 0) // Length: 0

	// Remaining bytes are zero-initialized, serving as padding.

	return buf
}

// ParseIdentifyResponse parses the payload (excluding Ethernet header)
func ParseIdentifyResponse(payload []byte) (*DCPPacket, error) {
	if len(payload) < 12 {
		return nil, errors.New("payload too short for DCP header")
	}

	pkt := &DCPPacket{}
	pkt.Header.FrameID = binary.BigEndian.Uint16(payload[0:2])
	pkt.Header.ServiceID = payload[2]
	pkt.Header.ServiceType = payload[3]
	pkt.Header.Xid = binary.BigEndian.Uint32(payload[4:8])
	pkt.Header.ResponseDelay = binary.BigEndian.Uint16(payload[8:10])
	pkt.Header.DataLength = binary.BigEndian.Uint16(payload[10:12])

	if pkt.Header.FrameID != FrameIDIdentifyRes {
		return nil, errors.New("not an identify response")
	}

	offset := 12
	end := offset + int(pkt.Header.DataLength)
	if end > len(payload) {
		end = len(payload) // Truncated?
	}

	for offset+4 <= end {
		opt := payload[offset]
		sub := payload[offset+1]
		length := binary.BigEndian.Uint16(payload[offset+2 : offset+4])
		
		blockEnd := offset + 4 + int(length)
		if blockEnd > end {
			break
		}

		block := DCPBlock{
			Option:    opt,
			SubOption: sub,
			Length:    length,
			Data:      make([]byte, length),
		}
		copy(block.Data, payload[offset+4:blockEnd])
		pkt.Blocks = append(pkt.Blocks, block)

		offset = blockEnd
		
		// Padding byte if length is odd
		if length%2 != 0 {
			offset++
		}
	}

	return pkt, nil
}

// ExtractIPInfo extracts IP, Mask, Gateway from blocks
func (pkt *DCPPacket) ExtractIPInfo() (net.IP, net.IPMask, net.IP) {
	for _, b := range pkt.Blocks {
		if b.Option == OptionIP && b.SubOption == SubOptionIPParameter {
			if len(b.Data) >= 12 {
				// Bytes 0-3: IP
				// Bytes 4-7: Mask
				// Bytes 8-11: Gateway
				ip := net.IP(append([]byte(nil), b.Data[0:4]...))
				mask := net.IPv4Mask(b.Data[4], b.Data[5], b.Data[6], b.Data[7])
				gw := net.IP(append([]byte(nil), b.Data[8:12]...))
				return ip, mask, gw
			}
		}
	}
	return nil, nil, nil
}

// ExtractName extracts NameOfStation
func (pkt *DCPPacket) ExtractName() string {
	for _, b := range pkt.Blocks {
		if b.Option == OptionDeviceProperties && b.SubOption == SubOptionNameOfStation {
			return string(b.Data)
		}
	}
	return ""
}

// ExtractVendorDeviceID extracts VendorID and DeviceID
func (pkt *DCPPacket) ExtractVendorDeviceID() (string, string) {
	for _, b := range pkt.Blocks {
		if b.Option == OptionDeviceProperties && b.SubOption == SubOptionDeviceID {
			if len(b.Data) >= 4 {
				// Vendor ID (2 bytes) + Device ID (2 bytes)
				vendor := binary.BigEndian.Uint16(b.Data[0:2])
				device := binary.BigEndian.Uint16(b.Data[2:4])
				return  toHex(vendor), toHex(device)
			}
		}
	}
	return "", ""
}

func toHex(v uint16) string {
	return fmt.Sprintf("0x%04X", v)
}