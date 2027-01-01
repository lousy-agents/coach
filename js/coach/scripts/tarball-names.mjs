/** The name that npm gives a package's tarball. */
export function tarballName(name, version) {
	return `${name.replace("@", "").replace("/", "-")}-${version}.tgz`;
}
