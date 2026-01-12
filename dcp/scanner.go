package dcp

import (
	"net"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

// ScanResult contains DCP discovery info
type ScanResult struct {
	MAC      string
	IP       net.IP
	Mask     net.IPMask
	Gateway  net.IP
	Name     string
	VendorID string
	DeviceID string
}

// StartScan starts a DCP scan on the given interface.
// It blocks for 'duration' seconds and sends results to the channel.
func StartScan(ifaceName string, srcMAC net.HardwareAddr, duration time.Duration, results chan<- ScanResult) error {
	// Open handle with short timeout to allow loop checking
	handle, err := pcap.OpenLive(ifaceName, 65536, true, 200*time.Millisecond)
	if err != nil {
		return err
	}
	defer handle.Close()

	if err := handle.SetBPFFilter("ether proto 0x8892"); err != nil {
		return err
	}

	// Send Identify Request
	eth := layers.Ethernet{
		SrcMAC:       srcMAC,
		DstMAC:       net.HardwareAddr{0x01, 0x0e, 0xcf, 0x00, 0x00, 0x00},
		EthernetType: layers.EthernetType(EtherTypeProfinet),
	}
	
	// Payload with XID
	payload := IdentifyRequestPayload(0x11223344) 
	
	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}
	if err := gopacket.SerializeLayers(buf, opts, &eth, gopacket.Payload(payload)); err != nil {
		return err
	}
	
	if err := handle.WritePacketData(buf.Bytes()); err != nil {
		return err
	}

	// Loop to read responses
	endTime := time.Now().Add(duration)
	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	
	for time.Now().Before(endTime) {
		packet, err := packetSource.NextPacket()
		if err == pcap.NextErrorTimeoutExpired {
			continue
		}
		if err != nil {
			// Some other error, maybe interface down?
			// We continue to try or return? 
			// If we return, we stop scanning. Let's log (if we could) and continue/retry?
			// For now, if timeout is not the issue, it might be serious.
			// But NextPacket might return EOF?
			continue
		}
		
		ethLayer := packet.Layer(layers.LayerTypeEthernet)
		if ethLayer == nil {
			continue
		}
		ethPkt, _ := ethLayer.(*layers.Ethernet)
		if ethPkt.EthernetType != layers.EthernetType(EtherTypeProfinet) {
			continue
		}
		
		dcpPkt, err := ParseIdentifyResponse(ethPkt.Payload)
		if err != nil {
			continue
		}
		
		ip, mask, gw := dcpPkt.ExtractIPInfo()
		name := dcpPkt.ExtractName()
		vid, did := dcpPkt.ExtractVendorDeviceID()
		
		results <- ScanResult{
			MAC:      ethPkt.SrcMAC.String(),
			IP:       ip,
			Mask:     mask,
			Gateway:  gw,
			Name:     name,
			VendorID: vid,
			DeviceID: did,
		}
	}
	return nil
}
