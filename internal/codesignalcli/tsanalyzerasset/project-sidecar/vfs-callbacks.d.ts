/**
 * The confined filesystem for a compiler whose API takes host callbacks (7.1). The compiler refuses a filesystem with a
 * callback left out, and reads the host's disk for one set to `serverFS.useOS`, so every one is answered from the
 * snapshot. The callbacks are declared structurally because the 7.1 package's types are not on this package's resolution
 * path.
 */
export interface ServerFsSentinels {
    readonly identity: symbol;
    readonly fakeStat: symbol;
    readonly error: symbol;
}
export declare function callbackFileSystem(record: Record<string, string>, serverFS: ServerFsSentinels, readStandardLibrary: (fileName: string) => string | null): {
    readFile: (fileName: string) => string | undefined;
    fileExists: (fileName: string) => boolean;
    directoryExists: (directoryName: string) => boolean;
    getAccessibleEntries: (directoryName: string) => {
        files: string[];
        directories: string[];
    };
    realpath: symbol;
    stat: symbol;
    writeFile: symbol;
    removeFile: symbol;
};
//# sourceMappingURL=vfs-callbacks.d.ts.map