package devtools

func terminalBundles() []terminalBundle {
	git := terminalBundle{
		tool: toolGit, name: scopedPortableGit.name, directory: portableGitBundle,
		entry: portableGitEntry, inspect: inspectPortableGitState,
	}
	return append([]terminalBundle{git}, nodeAndPNPMTerminalBundles()...)
}
