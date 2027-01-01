/**
 * The absolute path of the noshow-scan program that is installed for this machine. Run it without a shell.
 *
 * Throws an Error whose `code` is NOSHOW_SCAN_UNSUPPORTED_PLATFORM, NOSHOW_SCAN_NOT_INSTALLED,
 * NOSHOW_SCAN_DAMAGED_PACKAGE,
 * NOSHOW_SCAN_VERSION_MISMATCH or NOSHOW_SCAN_MISSING_PROGRAM.
 */
export function binaryPath(): string;
