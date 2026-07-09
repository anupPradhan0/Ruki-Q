//go:build windows

package winutil

import (
	"fmt"
	"net"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	afUnspecified          = 0
	gaaFlagIncludePrefix   = 0x0010
	ifTypeEthernetCSMACD   = 6
	ifTypeIEEE80211        = 71
	maxAdapterNameLength   = 256
	maxAdapterDescription  = 128
	maxAdapterAddressLength = 8
)

// NetworkAdapter describes a network interface from GetAdaptersAddresses.
type NetworkAdapter struct {
	Name         string
	FriendlyName string
	MAC          string
	IPv4         []string
	IPv6         []string
	DNSSuffix    string
	Type         string
}

type socketAddress struct {
	lpSockaddr *windows.RawSockaddrAny
	iSockaddrLength int32
}

type ipAdapterUnicastAddress struct {
	length             uint32
	next               *ipAdapterUnicastAddress
	address            socketAddress
	prefixOrigin       uint32
	suffixOrigin       uint32
	dadState           uint32
	validLifetime      uint32
	preferredLifetime  uint32
	leaseLifetime      uint32
	onLinkPrefixLength uint8
}

type ipAdapterAddresses struct {
	length                uint32
	ifIndex               uint32
	next                  *ipAdapterAddresses
	adapterName           *byte
	firstUnicastAddress   *ipAdapterUnicastAddress
	firstAnycastAddress   uintptr
	firstMulticastAddress uintptr
	firstDNSServerAddress uintptr
	dnsSuffix             *uint16
	description           *uint16
	friendlyName          *uint16
	physicalAddress       [maxAdapterAddressLength]byte
	physicalAddressLength uint32
	flags                 uint32
	mtu                   uint32
	ifType                uint32
	operStatus            uint32
}

// EnumerateAdapters returns network adapters via GetAdaptersAddresses.
func EnumerateAdapters() ([]NetworkAdapter, error) {
	iphlpapi := windows.NewLazySystemDLL("iphlpapi.dll")
	getAdaptersAddresses := iphlpapi.NewProc("GetAdaptersAddresses")

	const bufferOverflow = 111
	var size uint32 = 15000
	for {
		buf := make([]byte, size)
		ret, _, err := getAdaptersAddresses.Call(
			afUnspecified,
			gaaFlagIncludePrefix,
			0,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(unsafe.Pointer(&size)),
		)
		if ret == 0 {
			return parseAdapters(buf), nil
		}
		if ret == bufferOverflow {
			continue
		}
		return nil, fmt.Errorf("GetAdaptersAddresses status %d: %w", ret, err)
	}
}

func parseAdapters(buf []byte) []NetworkAdapter {
	var out []NetworkAdapter
	for ptr := (*ipAdapterAddresses)(unsafe.Pointer(&buf[0])); ptr != nil; ptr = ptr.next {
		if ptr.physicalAddressLength == 0 && ptr.firstUnicastAddress == nil {
			if ptr.next != nil {
				continue
			}
		}

		na := NetworkAdapter{
			Type: adapterType(ptr.ifType),
		}
		if ptr.adapterName != nil {
			na.Name = bytePtrToString(ptr.adapterName)
		}
		if ptr.friendlyName != nil {
			na.FriendlyName = windows.UTF16PtrToString(ptr.friendlyName)
		}
		if ptr.dnsSuffix != nil {
			na.DNSSuffix = windows.UTF16PtrToString(ptr.dnsSuffix)
		}
		if ptr.physicalAddressLength > 0 {
			na.MAC = formatMAC(ptr.physicalAddress[:ptr.physicalAddressLength])
		}

		for ua := ptr.firstUnicastAddress; ua != nil; ua = ua.next {
			ip := sockaddrToIP(ua.address)
			if ip == nil {
				continue
			}
			if v4 := ip.To4(); v4 != nil {
				na.IPv4 = append(na.IPv4, v4.String())
			} else if len(ip) == net.IPv6len {
				na.IPv6 = append(na.IPv6, ip.String())
			}
		}

		if len(na.IPv4) > 0 || len(na.IPv6) > 0 || na.MAC != "" {
			out = append(out, na)
		}
	}
	return out
}

func adapterType(t uint32) string {
	switch t {
	case ifTypeEthernetCSMACD:
		return "ethernet"
	case ifTypeIEEE80211:
		return "wifi"
	default:
		return fmt.Sprintf("type_%d", t)
	}
}

func formatMAC(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	s := fmt.Sprintf("%02x", b[0])
	for i := 1; i < len(b); i++ {
		s += fmt.Sprintf(":%02x", b[i])
	}
	return s
}

func bytePtrToString(p *byte) string {
	if p == nil {
		return ""
	}
	var b []byte
	for *p != 0 {
		b = append(b, *p)
		p = (*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 1))
	}
	return string(b)
}

func sockaddrToIP(sa socketAddress) net.IP {
	if sa.lpSockaddr == nil || sa.iSockaddrLength == 0 {
		return nil
	}
	raw := (*windows.RawSockaddrAny)(unsafe.Pointer(sa.lpSockaddr))
	switch raw.Addr.Family {
	case windows.AF_INET:
		sa4 := (*windows.RawSockaddrInet4)(unsafe.Pointer(sa.lpSockaddr))
		return sa4.Addr[:]
	case windows.AF_INET6:
		sa6 := (*windows.RawSockaddrInet6)(unsafe.Pointer(sa.lpSockaddr))
		return sa6.Addr[:]
	}
	return nil
}
