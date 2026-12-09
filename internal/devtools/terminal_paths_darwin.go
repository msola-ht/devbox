//go:build !ios

package devtools

func terminalBundles() []terminalBundle {
	return nodeAndPNPMTerminalBundles()
}
