package libvirt

import (
	"fmt"
	"unsafe"
)

// DomainGuestInfoOS holds operating system fields reported by the guest agent.
type DomainGuestInfoOS struct {
	ID            string
	Name          string
	PrettyName    string
	Version       string
	VersionID     string
	KernelRelease string
	KernelVersion string
	Machine       string
	Variant       string
	VariantID     string
}

// DomainGuestInfo holds owned guest agent information returned by GetGuestInfo.
type DomainGuestInfo struct {
	OS     *DomainGuestInfoOS
	Params []TypedParameter
}

// GetGuestInfo queries the guest agent for the requested DOMAIN_GUEST_INFO_*
// groups. Native typed parameter memory is released before returning.
func (d *Domain) GetGuestInfo(types DomainGuestInfoTypes, flags uint32) (*DomainGuestInfo, error) {
	var resultErr error
	result, err := domainCall(d, "virDomainGetGuestInfo", func(api *nativeAPI, ptr unsafe.Pointer) (*DomainGuestInfo, bool) {
		var memory unsafe.Pointer
		var count int32
		status := api.virDomainGetGuestInfo(ptr, types, &memory, &count, flags)
		if status < 0 {
			return nil, true
		}
		defer freeTypedParameters(api, memory, count)
		if count < 0 || (count > 0 && memory == nil) {
			resultErr = fmt.Errorf("libvirt: invalid guest info parameter count %d", count)
			return nil, false
		}
		if count == 0 {
			return &DomainGuestInfo{}, false
		}
		params, decodeErr := decodeTypedParameters(memory, count)
		if decodeErr != nil {
			resultErr = decodeErr
			return nil, false
		}
		return decodeDomainGuestInfo(params), false
	})
	if err != nil {
		return nil, err
	}
	return result, resultErr
}

func decodeDomainGuestInfo(params []TypedParameter) *DomainGuestInfo {
	info := &DomainGuestInfo{Params: params}
	var osInfo DomainGuestInfoOS
	hasOS := false
	for _, param := range params {
		value, ok := param.Value.(string)
		if !ok {
			continue
		}
		switch param.Field {
		case DOMAIN_GUEST_INFO_OS_ID:
			osInfo.ID = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_NAME:
			osInfo.Name = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_PRETTY_NAME:
			osInfo.PrettyName = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_VERSION:
			osInfo.Version = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_VERSION_ID:
			osInfo.VersionID = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_KERNEL_RELEASE:
			osInfo.KernelRelease = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_KERNEL_VERSION:
			osInfo.KernelVersion = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_MACHINE:
			osInfo.Machine = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_VARIANT:
			osInfo.Variant = value
			hasOS = true
		case DOMAIN_GUEST_INFO_OS_VARIANT_ID:
			osInfo.VariantID = value
			hasOS = true
		}
	}
	if hasOS {
		info.OS = &osInfo
	}
	return info
}
