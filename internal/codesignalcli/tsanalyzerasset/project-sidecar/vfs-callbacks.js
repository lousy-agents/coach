/**
 * The confined filesystem for a compiler whose API takes host callbacks (7.1). The compiler refuses a filesystem with a
 * callback left out, and reads the host's disk for one set to `serverFS.useOS`, so every one is answered from the
 * snapshot. The callbacks are declared structurally because the 7.1 package's types are not on this package's resolution
 * path.
 */
export function callbackFileSystem(record, serverFS, readStandardLibrary) {
    const files = new Map(Object.entries(record));
    const directories = directoryListings(files.keys());
    const listingOf = (name) => directories.get(name.length > 1 ? name.replace(/\/$/, "") : name);
    return {
        // A miss is undefined, which this API reports as "no such file". The snapshot adds one read from outside itself: a
        // standard library declaration file.
        readFile: (fileName) => files.get(fileName) ?? readStandardLibrary(fileName) ?? undefined,
        fileExists: (fileName) => files.has(fileName),
        directoryExists: (directoryName) => listingOf(directoryName) !== undefined,
        getAccessibleEntries: (directoryName) => {
            const listing = listingOf(directoryName);
            return { files: [...(listing?.files ?? [])], directories: [...(listing?.directories ?? [])] };
        },
        realpath: serverFS.identity,
        stat: serverFS.fakeStat,
        writeFile: serverFS.error,
        removeFile: serverFS.error,
    };
}
function directoryListings(paths) {
    const listings = new Map();
    const listing = (directory) => {
        const found = listings.get(directory) ?? { files: new Set(), directories: new Set() };
        listings.set(directory, found);
        return found;
    };
    listing("/");
    for (const path of paths) {
        const segments = path.split("/").filter(Boolean);
        const name = segments.pop();
        let parent = "";
        for (const segment of segments) {
            listing(parent || "/").directories.add(segment);
            parent = `${parent}/${segment}`;
        }
        if (name !== undefined)
            listing(parent || "/").files.add(name);
    }
    return listings;
}
//# sourceMappingURL=vfs-callbacks.js.map