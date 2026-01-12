package dcp

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
)

func TestIdentifyRequestPayload(t *testing.T) {
	xid := uint32(0x12345678)
	payload := IdentifyRequestPayload(xid)

	if len(payload) < 46 {
		t.Errorf("Payload length %d is less than minimum 46", len(payload))
	}

	frameID := binary.BigEndian.Uint16(payload[0:2])
	if frameID != FrameIDIdentifyReq {
		t.Errorf("Expected FrameID %x, got %x", FrameIDIdentifyReq, frameID)
	}

	// Check padding is zero
	if payload[len(payload)-1] != 0 {
		t.Errorf("Padding byte is not zero")
	}
}

func TestParseIdentifyResponse(t *testing.T) {
	// Build a mock response payload
	buf := new(bytes.Buffer)

	// Header
	binary.Write(buf, binary.BigEndian, uint16(FrameIDIdentifyRes)) // FrameID
	buf.WriteByte(ServiceIDIdentify)                                // ServiceID
	buf.WriteByte(ServiceTypeResponseSuccess)                       // ServiceType
	binary.Write(buf, binary.BigEndian, uint32(0x12345678))         // Xid
	binary.Write(buf, binary.BigEndian, uint16(0))                  // ResponseDelay
	
	// Blocks
	blocks := new(bytes.Buffer)
	
	// NameOfStation "plc1"
	blocks.WriteByte(OptionDeviceProperties)
	blocks.WriteByte(SubOptionNameOfStation)
	binary.Write(blocks, binary.BigEndian, uint16(4))
	blocks.WriteString("plc1")

	// IP 192.168.0.10, /24, 192.168.0.1
	blocks.WriteByte(OptionIP)
	blocks.WriteByte(SubOptionIPParameter)
	binary.Write(blocks, binary.BigEndian, uint16(12))
	blocks.Write([]byte{192, 168, 0, 10})
	blocks.Write([]byte{255, 255, 255, 0})
	blocks.Write([]byte{192, 168, 0, 1})

	// Vendor 0x002A, Device 0x0301
	blocks.WriteByte(OptionDeviceProperties)
	blocks.WriteByte(SubOptionDeviceID)
	binary.Write(blocks, binary.BigEndian, uint16(4))
	binary.Write(blocks, binary.BigEndian, uint16(0x002A))
	binary.Write(blocks, binary.BigEndian, uint16(0x0301))

	// Write DataLength
	binary.Write(buf, binary.BigEndian, uint16(blocks.Len()))
	
	// Append Blocks
	buf.Write(blocks.Bytes())

	pkt, err := ParseIdentifyResponse(buf.Bytes())
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Verify Name
	name := pkt.ExtractName()
	if name != "plc1" {
		t.Errorf("Expected name plc1, got %q", name)
	}

	// Verify IP
	ip, mask, gw := pkt.ExtractIPInfo()
	if !ip.Equal(net.ParseIP("192.168.0.10")) {
		t.Errorf("Expected IP 192.168.0.10, got %v", ip)
	}
	ones, _ := mask.Size()
	if ones != 24 {
		t.Errorf("Expected mask /24, got /%d", ones)
	}
	if !gw.Equal(net.ParseIP("192.168.0.1")) {
		t.Errorf("Expected GW 192.168.0.1, got %v", gw)
	}

	// Verify Vendor
	vendor, device := pkt.ExtractVendorDeviceID()
	if vendor != "0x002A" || device != "0x0301" {
		t.Errorf("Expected Vendor 0x002A Device 0x0301, got %s %s", vendor, device)
	}
}
