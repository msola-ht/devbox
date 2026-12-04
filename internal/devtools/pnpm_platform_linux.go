package devtools

import (
	"context"
	"debug/elf"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"devbox/internal/localcmd"
)

func pnpmReleaseSupported(platform hostPlatform) bool {
	return platform.distroID == "ubuntu" && platformVersionAtLeast(platform.distroVersion, 20, 4)
}

func checkPNPMExecutable(ctx context.Context, file *os.File) error {
	exe, err := elf.NewFile(file)
	if err != nil {
		return err
	}
	defer exe.Close()
	machine, loader := elf.EM_X86_64, "/lib64/ld-linux-x86-64.so.2"
	if runtime.GOARCH == "arm64" {
		machine, loader = elf.EM_AARCH64, "/lib/ld-linux-aarch64.so.1"
	}
	if exe.Class != elf.ELFCLASS64 || exe.Machine != machine || (exe.Type != elf.ET_EXEC && exe.Type != elf.ET_DYN) {
		return errors.New("Linux 可执行文件架构不匹配")
	}
	loaderFound := false
	for _, program := range exe.Progs {
		if program.Type == elf.PT_INTERP && program.Filesz == uint64(len(loader)+1) {
			name := make([]byte, program.Filesz)
			_, err := program.ReadAt(name, 0)
			loaderFound = err == nil && string(name) == loader+"\x00"
			break
		}
	}
	if !loaderFound {
		return errors.New("发行包未使用当前 Ubuntu 平台的 glibc 加载器")
	}
	if _, err := os.Stat(loader); err != nil {
		return fmt.Errorf("本机缺少 glibc 加载器：%w", err)
	}
	symbols, err := exe.ImportedSymbols()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := localcmd.Output(ctx, "/usr/bin/getconf", []string{"GNU_LIBC_VERSION"}, nil)
	if err != nil {
		return fmt.Errorf("无法读取本机 glibc 版本：%w", err)
	}
	host, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "glibc ")
	if !ok {
		return errors.New("无法确认本机 glibc 版本")
	}
	var highest [3]int
	var requirement string
	for _, symbol := range symbols {
		required, ok := strings.CutPrefix(symbol.Version, "GLIBC_")
		if !ok {
			continue
		}
		version, ok := glibcVersion(required)
		if !ok {
			return fmt.Errorf("发行包使用了未声明版本的 glibc 接口：%s", symbol.Version)
		}
		if lessLibc(highest, version) {
			highest, requirement = version, required
		}
	}
	version, ok := glibcVersion(host)
	if !ok {
		return errors.New("无法确认本机 glibc 版本")
	}
	if lessLibc(version, highest) {
		return fmt.Errorf("此版本需要 glibc %s 或更新版本，本机为 %s", requirement, host)
	}
	return nil
}

func glibcVersion(version string) ([3]int, bool) {
	var result [3]int
	parts := strings.Split(version, ".")
	if len(parts) < 2 || len(parts) > len(result) {
		return result, false
	}
	for index, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return result, false
		}
		result[index] = number
	}
	return result, true
}

func lessLibc(a, b [3]int) bool {
	for index := range a {
		if a[index] != b[index] {
			return a[index] < b[index]
		}
	}
	return false
}
