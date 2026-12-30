package libvirt

import (
	"runtime"
	"testing"
	"unsafe"
)

func buildGuestInfoParams(fields map[string]string) ([]cTypedParameter, [][]byte) {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	params := make([]cTypedParameter, len(keys))
	buffers := make([][]byte, len(keys))
	for i, key := range keys {
		copy(params[i].field[:], key)
		params[i].type_ = int32(TypedParameterString)
		buf := append([]byte(fields[key]), 0)
		buffers[i] = buf
		*(*unsafe.Pointer)(unsafe.Pointer(&params[i].value)) = unsafe.Pointer(&buf[0])
	}
	return params, buffers
}

func TestDomainGetGuestInfoOwnsDecodedStrings(t *testing.T) {
	tests := []struct {
		name   string
		fields map[string]string
		want   DomainGuestInfoOS
	}{
		{
			name: "linux",
			fields: map[string]string{
				DOMAIN_GUEST_INFO_OS_ID:             "ubuntu",
				DOMAIN_GUEST_INFO_OS_NAME:           "Ubuntu",
				DOMAIN_GUEST_INFO_OS_PRETTY_NAME:    "Ubuntu 24.04.1 LTS",
				DOMAIN_GUEST_INFO_OS_VERSION:        "24.04.1 LTS (Noble Numbat)",
				DOMAIN_GUEST_INFO_OS_VERSION_ID:     "24.04",
				DOMAIN_GUEST_INFO_OS_KERNEL_RELEASE: "6.8.0-45-generic",
				DOMAIN_GUEST_INFO_OS_KERNEL_VERSION: "#45-Ubuntu SMP PREEMPT_DYNAMIC",
				DOMAIN_GUEST_INFO_OS_MACHINE:        "x86_64",
				DOMAIN_GUEST_INFO_OS_VARIANT:        "Server",
				DOMAIN_GUEST_INFO_OS_VARIANT_ID:     "server",
			},
			want: DomainGuestInfoOS{
				ID:            "ubuntu",
				Name:          "Ubuntu",
				PrettyName:    "Ubuntu 24.04.1 LTS",
				Version:       "24.04.1 LTS (Noble Numbat)",
				VersionID:     "24.04",
				KernelRelease: "6.8.0-45-generic",
				KernelVersion: "#45-Ubuntu SMP PREEMPT_DYNAMIC",
				Machine:       "x86_64",
				Variant:       "Server",
				VariantID:     "server",
			},
		},
		{
			name: "windows",
			fields: map[string]string{
				DOMAIN_GUEST_INFO_OS_ID:             "mswindows",
				DOMAIN_GUEST_INFO_OS_NAME:           "Microsoft Windows",
				DOMAIN_GUEST_INFO_OS_PRETTY_NAME:    "Windows 11 Pro",
				DOMAIN_GUEST_INFO_OS_VERSION:        "Microsoft Windows 11",
				DOMAIN_GUEST_INFO_OS_VERSION_ID:     "11",
				DOMAIN_GUEST_INFO_OS_KERNEL_RELEASE: "22631",
				DOMAIN_GUEST_INFO_OS_KERNEL_VERSION: "10.0",
				DOMAIN_GUEST_INFO_OS_MACHINE:        "x86_64",
				DOMAIN_GUEST_INFO_OS_VARIANT:        "client",
				DOMAIN_GUEST_INFO_OS_VARIANT_ID:     "client",
			},
			want: DomainGuestInfoOS{
				ID:            "mswindows",
				Name:          "Microsoft Windows",
				PrettyName:    "Windows 11 Pro",
				Version:       "Microsoft Windows 11",
				VersionID:     "11",
				KernelRelease: "22631",
				KernelVersion: "10.0",
				Machine:       "x86_64",
				Variant:       "client",
				VariantID:     "client",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			params, buffers := buildGuestInfoParams(tc.fields)
			freed := false
			api := &nativeAPI{generatedNativeAPI: generatedNativeAPI{
				virDomainGetGuestInfo: func(_ unsafe.Pointer, types uint32, out *unsafe.Pointer, count *int32, flags uint32) int32 {
					if types != DOMAIN_GUEST_INFO_OS || flags != 0 {
						t.Errorf("unexpected GetGuestInfo arguments: types=%d flags=%d", types, flags)
					}
					*out = unsafe.Pointer(&params[0])
					*count = int32(len(params))
					return 0
				},
				virTypedParamsFree: func(_ unsafe.Pointer, _ int32) {
					freed = true
					for _, buf := range buffers {
						buf[0] = 'X'
					}
				},
			}}
			handle := byte(1)
			domain := newDomain(api, unsafe.Pointer(&handle))
			info, err := domain.GetGuestInfo(DOMAIN_GUEST_INFO_OS, 0)
			runtime.KeepAlive(params)
			runtime.KeepAlive(buffers)
			if err != nil {
				t.Fatalf("GetGuestInfo: %v", err)
			}
			if !freed {
				t.Fatal("GetGuestInfo did not free native typed parameters")
			}
			if info.OS == nil || *info.OS != tc.want {
				t.Fatalf("unexpected OS info: got %#v want %#v", info.OS, tc.want)
			}
		})
	}
}

func TestDomainGetGuestInfoErrorAndEdgeCases(t *testing.T) {
	t.Run("decode failure frees native params", func(t *testing.T) {
		params := make([]cTypedParameter, 1)
		copy(params[0].field[:], DOMAIN_GUEST_INFO_OS_ID)
		params[0].type_ = 999
		freed := false
		api := &nativeAPI{generatedNativeAPI: generatedNativeAPI{
			virDomainGetGuestInfo: func(_ unsafe.Pointer, _ uint32, out *unsafe.Pointer, count *int32, _ uint32) int32 {
				*out = unsafe.Pointer(&params[0])
				*count = 1
				return 0
			},
			virTypedParamsFree: func(_ unsafe.Pointer, _ int32) {
				freed = true
			},
		}}
		handle := byte(1)
		info, err := newDomain(api, unsafe.Pointer(&handle)).GetGuestInfo(DOMAIN_GUEST_INFO_OS, 0)
		runtime.KeepAlive(params)
		if !freed {
			t.Fatal("decode failure did not free native typed parameters")
		}
		if err == nil || info != nil {
			t.Fatalf("expected decode error, got info=%#v err=%v", info, err)
		}
	})

	t.Run("zero parameters", func(t *testing.T) {
		freed := false
		api := &nativeAPI{generatedNativeAPI: generatedNativeAPI{
			virDomainGetGuestInfo: func(_ unsafe.Pointer, _ uint32, out *unsafe.Pointer, count *int32, _ uint32) int32 {
				*out = nil
				*count = 0
				return 0
			},
			virTypedParamsFree: func(_ unsafe.Pointer, _ int32) {
				freed = true
			},
		}}
		handle := byte(1)
		info, err := newDomain(api, unsafe.Pointer(&handle)).GetGuestInfo(DOMAIN_GUEST_INFO_OS, 0)
		if err != nil {
			t.Fatalf("GetGuestInfo: %v", err)
		}
		if freed {
			t.Fatal("virTypedParamsFree should not be called for nil pointer")
		}
		if info == nil || info.OS != nil {
			t.Fatalf("expected empty GuestInfo, got %#v", info)
		}
	})

	t.Run("native error does not free nil params", func(t *testing.T) {
		freed := false
		api := &nativeAPI{generatedNativeAPI: generatedNativeAPI{
			virDomainGetGuestInfo: func(_ unsafe.Pointer, _ uint32, out *unsafe.Pointer, count *int32, _ uint32) int32 {
				*out = nil
				*count = 0
				return -1
			},
			virTypedParamsFree: func(_ unsafe.Pointer, _ int32) {
				freed = true
			},
		}}
		handle := byte(1)
		info, err := newDomain(api, unsafe.Pointer(&handle)).GetGuestInfo(DOMAIN_GUEST_INFO_OS, 0)
		if err == nil || info != nil {
			t.Fatalf("expected native error, got info=%#v err=%v", info, err)
		}
		if freed {
			t.Fatal("native error freed nil typed parameters")
		}
	})
}
