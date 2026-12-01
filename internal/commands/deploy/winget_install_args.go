package deploy

import "regexp"

var packageVersionPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)

// IsValidPackageVersion reports whether a requested package version can be passed to a
// package manager. An empty version means the latest one.
func IsValidPackageVersion(version string) bool {
	return version == "" || (len(version) <= 128 && packageVersionPattern.MatchString(version))
}

// wingetInstallArgs are the arguments of a machine-wide install. winget runs directly, not
// through PowerShell, so its exit code reports failures and the package id and version
// are never parsed by a shell. The repository of a package of the console's private
// winget repository is pinned with --source, so winget doesn't search the other sources,
// which may be unreachable or broken, e.g. winget's own source under SYSTEM
func wingetInstallArgs(packageID, version, repository string) []string {
	args := []string{"install", "--id", packageID, "--exact"}
	if version != "" {
		args = append(args, "--version", version)
	}
	if repository != "" {
		args = append(args, "--source", repository)
	}
	return append(args, "--scope", "machine", "--silent", "--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity")
}

// wingetUninstallArgs are the arguments that remove every installed version of a package
func wingetUninstallArgs(packageID, repository string) []string {
	args := []string{"uninstall", "--id", packageID, "--exact"}
	if repository != "" {
		args = append(args, "--source", repository)
	}
	return append(args, "--all-versions", "--silent", "--accept-source-agreements", "--disable-interactivity")
}
