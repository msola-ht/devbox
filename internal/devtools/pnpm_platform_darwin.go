package devtools

import (
	"context"
	"debug/macho"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/sys/unix"
)

var pnpmMacOSVersion = sync.OnceValue(func() string {
	version, _ := unix.Sysctl("kern.osproductversion")
	return version
})

func pnpmReleaseSupported(hostPlatform) bool {
	return platformVersionAtLeast(pnpmMacOSVersion(), 11, 0)
}

func checkPNPMExecutable(_ context.Context, file *os.File) error {
	exe, err := macho.NewFile(file)
	if err != nil {
		return err
	}
	defer exe.Close()
	want := macho.CpuAmd64
	if runtime.GOARCH == "arm64" {
		want = macho.CpuArm64
	}
	if exe.Type != macho.TypeExec || exe.Cpu != want {
		return errors.New("macOS 可执行文件架构不匹配")
	}
	var minimum uint32
	for _, load := range exe.Loads {
		raw := load.Raw()
		if len(raw) < 8 {
			continue
		}
		// LC_BUILD_VERSION encodes platform + minos. Older targets can use LC_VERSION_MIN_MACOSX.
		switch exe.ByteOrder.Uint32(raw) {
		case 0x32:
			if len(raw) >= 24 && exe.ByteOrder.Uint32(raw[8:]) == 1 {
				minimum = max(minimum, exe.ByteOrder.Uint32(raw[12:]))
			}
		case 0x24:
			if len(raw) >= 16 {
				minimum = max(minimum, exe.ByteOrder.Uint32(raw[8:]))
			}
		}
	}
	parts := strings.Split(pnpmMacOSVersion(), ".")
	var host uint32
	for index, part := range parts {
		if index > 2 {
			break
		}
		value, err := strconv.ParseUint(part, 10, 16)
		if err != nil {
			return err
		}
		host |= uint32(value) << (16 - 8*index)
	}
	if minimum == 0 {
		return errors.New("发行包未声明 macOS 兼容版本")
	}
	if host < minimum {
		return fmt.Errorf("此版本需要 macOS %d.%d.%d 或更新版本", minimum>>16, minimum>>8&255, minimum&255)
	}
	return nil
}
