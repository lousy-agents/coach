/**
 * The confined filesystem for a compiler whose API takes host callbacks (7.1). A callback that is left out is served from
 * the host's disk, so every one is answered here. The callbacks are declared structurally because the 7.1 package's types
 * are not on this package's resolution path.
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