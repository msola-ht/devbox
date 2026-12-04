package devtools

import (
	"context"
	"debug/pe"
	"errors"
	"fmt"
	"os"
	"runtime"

	"golang.org/x/sys/windows"
)

func pnpmReleaseSupported(hostPlatform) bool {
	version := windows.RtlGetVersion()
	// The upstream ARM64 build is tested on Windows 11; do not offer it on Windows 10 ARM.
	return version.MajorVersion >= 10 && (runtime.GOARCH != "arm64" || version.BuildNumber >= 22000)
}

func checkPNPMExecutable(_ context.Context, file *os.File) error {
	exe, err := pe.NewFile(file)
	if err != nil {
		return err
	}
	defer exe.Close()
	header, ok := exe.OptionalHeader.(*pe.OptionalHeader64)
	want := uint16(pe.IMAGE_FILE_MACHINE_AMD64)
	if runtime.GOARCH == "arm64" {
		want = pe.IMAGE_FILE_MACHINE_ARM64
	}
	if !ok || exe.Machine != want || exe.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 ||
		exe.Characteristics&pe.IMAGE_FILE_DLL != 0 || header.Subsystem != 3 {
		return errors.New("Windows 控制台可执行文件架构不匹配")
	}
	osMinimum := uint32(header.MajorOperatingSystemVersion)<<16 | uint32(header.MinorOperatingSystemVersion)
	subsystem := uint32(header.MajorSubsystemVersion)<<16 | uint32(header.MinorSubsystemVersion)
	minimum := max(osMinimum, subsystem)
	host := windows.RtlGetVersion()
	if host.MajorVersion<<16|host.MinorVersion < minimum {
		return fmt.Errorf("此发行包要求 Windows 内核 %d.%d 或更新版本", minimum>>16, minimum&65535)
	}
	return nil
}
